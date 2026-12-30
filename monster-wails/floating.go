package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	goruntime "runtime"
	"strconv"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"monster-wails/internal/domain"
	"monster-wails/internal/floating"
	"monster-wails/internal/types"
	"monster-wails/internal/windowutil"
)

// #region 浮窗进程常量

const (
	// floatingArg 浮窗子进程启动参数
	floatingArg = "--floating"
	// floatingParentPidArg 浮窗子进程父进程 PID 参数前缀
	floatingParentPidArg = "--parent-pid="
	// heartbeatInterval 主进程心跳写入间隔
	heartbeatInterval = 2 * time.Second
	// floatingWatchInterval 浮窗进程监听主进程心跳与设置变更的间隔
	floatingWatchInterval = 500 * time.Millisecond
	// floatingStartupDelay 启动恢复浮窗的延迟（等待主窗口 WebView 初始化完成，避免 Windows 启动竞争）
	floatingStartupDelay = 300 * time.Millisecond
	// heartbeatTimeoutMs 主进程心跳超时阈值（超时后浮窗自动退出，避免孤儿窗口）
	heartbeatTimeoutMs = 6000
)

// errFloatingUnavailable 浮窗子进程可执行文件不可用
var errFloatingUnavailable = errors.New("浮窗程序路径获取失败")

// #endregion

// #region 浮窗进程生命周期（主进程侧）

// isFloatingProcess 判断当前进程是否为浮窗子进程
func isFloatingProcess() bool {
	for _, arg := range os.Args[1:] {
		if arg == floatingArg {
			return true
		}
	}
	return false
}

// parentProcessID 从启动参数解析父进程 PID（未携带或非法时返回 0，回退纯心跳超时检测）
func parentProcessID(args []string) int {
	for _, arg := range args {
		if strings.HasPrefix(arg, floatingParentPidArg) {
			pid, err := strconv.Atoi(strings.TrimPrefix(arg, floatingParentPidArg))
			if err == nil && pid > 0 {
				return pid
			}
		}
	}
	return 0
}

// startMainServices 主进程启动：写入初始计时快照与心跳，并按设置恢复浮窗与采集镜像窗
func (a *App) startMainServices() {
	a.persistTimerState()
	a.startTray()
	go a.runHeartbeat()
	if a.currentSettings().FloatingMode {
		time.AfterFunc(floatingStartupDelay, func() {
			if err := a.startFloatingWindow(); err != nil {
				println("恢复浮窗失败:", err.Error())
			}
		})
	}
	if a.currentSettings().FloatingCaptureMirror {
		time.AfterFunc(floatingStartupDelay, func() {
			// 主进程已关闭时不允许延迟任务再拉起子进程
			select {
			case <-a.stopSync:
				return
			default:
			}
			if err := startCaptureMirrorWindowFn(a); err != nil {
				logStartup("restore capture mirror err: %v", err)
				println("恢复采集镜像窗失败:", err.Error())
			}
		})
	}
}

// startFloatingWindow 拉起浮窗子进程（幂等：已在运行时不重复拉起）
func (a *App) startFloatingWindow() error {
	a.floatingMu.Lock()
	defer a.floatingMu.Unlock()
	if a.floatingCmd != nil {
		return nil
	}
	executable, err := os.Executable()
	if err != nil {
		return errFloatingUnavailable
	}
	cmd := exec.Command(executable, floatingArg, fmt.Sprintf("%s%d", floatingParentPidArg, os.Getpid()))
	if err := cmd.Start(); err != nil {
		logStartup("startFloatingWindow err: %v", err)
		return err
	}
	logStartup("startFloatingWindow ok (pid=%d)", cmd.Process.Pid)
	a.floatingCmd = cmd
	// 子进程退出后回收句柄并清空引用，允许再次开启
	go func() {
		_ = cmd.Wait()
		a.floatingMu.Lock()
		if a.floatingCmd == cmd {
			a.floatingCmd = nil
		}
		a.floatingMu.Unlock()
	}()
	return nil
}

// stopFloatingWindow 关闭浮窗子进程（未运行时为空操作）
func (a *App) stopFloatingWindow() {
	a.floatingMu.Lock()
	defer a.floatingMu.Unlock()
	if a.floatingCmd == nil || a.floatingCmd.Process == nil {
		return
	}
	_ = a.floatingCmd.Process.Kill()
	a.floatingCmd = nil
}

// stopServices 停止心跳、浮窗子进程与采集镜像子进程（主进程关闭前调用）
func (a *App) stopServices() {
	a.stopOnce.Do(func() {
		if a.stopSync != nil {
			close(a.stopSync)
		}
	})
	if !a.floatingOnly {
		a.stopFloatingWindow()
		a.stopCaptureMirrorWindow()
	}
}

// #endregion

// #region 计时状态持久化与心跳（主进程侧）

// persistTimerState 将当前计时快照与心跳落盘，供浮窗进程读取（浮窗进程不写，避免覆盖主进程状态）
func (a *App) persistTimerState() {
	if a.floatingOnly {
		return
	}
	a.persistTimerMu.Lock()
	defer a.persistTimerMu.Unlock()
	state := types.TimerRuntimeState{
		TimerState:  a.timer.State(),
		HeartbeatAt: time.Now().UnixMilli(),
	}
	if values, ok := a.readSnapshot(); ok {
		state.FormSnapshot = &values
	}
	a.snapshotMu.Lock()
	state.ActiveDate = a.activeDate
	a.snapshotMu.Unlock()
	if err := a.store.SaveTimerState(state); err != nil {
		logStartup("persistTimerState err: %v", err)
		println("保存计时状态失败:", err.Error())
	}
}

// runHeartbeat 周期性刷新主进程心跳
func (a *App) runHeartbeat() {
	ticker := time.NewTicker(heartbeatInterval)
	defer ticker.Stop()
	for {
		select {
		case <-a.stopSync:
			return
		case <-ticker.C:
			a.persistTimerState()
		}
	}
}

// #endregion

// #region 浮窗进程同步看门狗（浮窗进程侧）

// restoreFloatingPosition 按磁盘最新设置恢复浮窗位置（原生绝对坐标，支持多显示器负坐标）
func (a *App) restoreFloatingPosition() {
	stored, err := a.store.LoadSettings()
	if err != nil || stored == nil {
		logStartup("restoreFloatingPosition load err: %v", err)
		return
	}
	settings := domain.MergeSettings(*stored)
	var moveErr error
	if settings.HasFloatingPosition {
		moveErr = floating.SetWindowPosition(settings.FloatingX, settings.FloatingY)
	} else {
		moveErr = floating.CenterWindow()
	}
	if moveErr != nil {
		logStartup("restoreFloatingPosition move err: %v (hasPos=%v, x=%d, y=%d)", moveErr, settings.HasFloatingPosition, settings.FloatingX, settings.FloatingY)
		return
	}
	logStartup("restoreFloatingPosition ok (hasPos=%v, x=%d, y=%d)", settings.HasFloatingPosition, settings.FloatingX, settings.FloatingY)
}

// startFloatingServices 浮窗进程启动：置顶、恢复位置、应用穿透并启动看门狗
func (a *App) startFloatingServices(ctx context.Context) {
	floating.ConfigureWindow()
	runtime.WindowSetAlwaysOnTop(ctx, true)
	settings := a.currentSettings()
	a.restoreFloatingPosition()
	appliedClickThrough := false
	if settings.FloatingClickThrough {
		if err := floating.SetClickThrough(true); err != nil {
			println("应用浮窗鼠标穿透失败（看门狗将重试）:", err.Error())
		} else {
			appliedClickThrough = true
		}
	}
	go a.watchMainProcess(ctx, settings.FloatingResetAt, appliedClickThrough)
}

// watchMainProcess 监听主进程存活、心跳与浮窗设置变更（重置位置 / 鼠标穿透）
func (a *App) watchMainProcess(ctx context.Context, lastResetAt int64, lastClickThrough bool) {
	ticker := time.NewTicker(floatingWatchInterval)
	defer ticker.Stop()
	parentPID := parentProcessID(os.Args[1:])
	for {
		select {
		case <-a.stopSync:
			return
		case <-ticker.C:
			// 主进程被任务管理器强杀时，0.5s 内直接退出浮窗，避免空等心跳超时残留报错
			if parentPID > 0 && !windowutil.IsProcessAlive(parentPID) {
				logStartup("watchMainProcess: parent pid=%d exited, quitting floating window", parentPID)
				runtime.Quit(ctx)
				return
			}
			runtimeState, err := a.store.LoadTimerState()
			if err != nil || runtimeState == nil || time.Now().UnixMilli()-runtimeState.HeartbeatAt > heartbeatTimeoutMs {
				runtime.Quit(ctx)
				return
			}
			stored, err := a.store.LoadSettings()
			if err != nil || stored == nil {
				continue
			}
			next := domain.MergeSettings(*stored)
			a.settingsMu.Lock()
			a.settings.FloatingResetAt = next.FloatingResetAt
			a.settings.FloatingClickThrough = next.FloatingClickThrough
			a.settingsMu.Unlock()
			if next.FloatingResetAt != lastResetAt {
				lastResetAt = next.FloatingResetAt
				if err := floating.CenterWindow(); err != nil {
					logStartup("watchMainProcess center err: %v", err)
				}
			}
			if next.FloatingClickThrough != lastClickThrough {
				// 原生应用成功后才更新缓存，失败时下一拍自动重试
				if err := floating.SetClickThrough(next.FloatingClickThrough); err != nil {
					println("切换浮窗鼠标穿透失败:", err.Error())
				} else {
					lastClickThrough = next.FloatingClickThrough
				}
			}
		}
	}
}

// #endregion

// #region 采集镜像子进程

const (
	// captureMirrorArg 采集镜像子进程启动参数
	captureMirrorArg = "--capture-mirror"
	// captureMirrorWindowTitle 采集镜像窗口标题（固定后缀供 GameCast 精确匹配）
	captureMirrorWindowTitle = windowTitle + "（采集镜像）"
	// captureMirrorInstanceID 采集镜像子进程单实例标识（与原浮窗、主进程互不冲突）
	captureMirrorInstanceID = "com.wails.monster-wails.capture-mirror"
	// captureMirrorWatchInterval 门控事件探测与镜像双态样式同步节拍（保证门控响应及时）
	captureMirrorWatchInterval = 100 * time.Millisecond
	// captureMirrorHeartbeatCheckTicks 每多少个 100ms 节拍检查一次父进程与心跳（5 拍即 500ms，与原浮窗节奏一致）
	captureMirrorHeartbeatCheckTicks = 5
	// captureMirrorMaxGateOpenDuration 旧版无会话租约门控放行最长持续兜底时长（持会话租约的采集端不受此限；租约遗弃立即收回）
	captureMirrorMaxGateOpenDuration = 3 * time.Second
)

var (
	// startCaptureMirrorWindowFn 拉起采集镜像子进程方法（包级变量便于单测替换，禁止单测真拉起窗口进程）
	startCaptureMirrorWindowFn = (*App).startCaptureMirrorWindow
	// stopCaptureMirrorWindowFn 关闭采集镜像子进程方法（包级变量便于单测替换）
	stopCaptureMirrorWindowFn = (*App).stopCaptureMirrorWindow
)

// isCaptureMirrorProcess 判断当前进程是否为采集镜像子进程
func isCaptureMirrorProcess() bool {
	for _, arg := range os.Args[1:] {
		if arg == captureMirrorArg {
			return true
		}
	}
	return false
}

// startCaptureMirrorWindow 拉起采集镜像子进程（幂等：已在运行时不重复拉起）
func (a *App) startCaptureMirrorWindow() error {
	a.mirrorMu.Lock()
	defer a.mirrorMu.Unlock()
	if a.mirrorCmd != nil {
		return nil
	}
	executable, err := os.Executable()
	if err != nil {
		return errFloatingUnavailable
	}
	cmd := exec.Command(executable, captureMirrorArg, fmt.Sprintf("%s%d", floatingParentPidArg, os.Getpid()))
	if err := cmd.Start(); err != nil {
		logStartup("startCaptureMirrorWindow err: %v", err)
		return err
	}
	logStartup("startCaptureMirrorWindow ok (pid=%d)", cmd.Process.Pid)
	a.mirrorCmd = cmd
	// 子进程退出后回收句柄并清空引用，允许再次开启
	go func() {
		_ = cmd.Wait()
		a.mirrorMu.Lock()
		if a.mirrorCmd == cmd {
			a.mirrorCmd = nil
		}
		a.mirrorMu.Unlock()
	}()
	return nil
}

// stopCaptureMirrorWindow 关闭采集镜像子进程（未运行时为空操作）
func (a *App) stopCaptureMirrorWindow() {
	a.mirrorMu.Lock()
	defer a.mirrorMu.Unlock()
	if a.mirrorCmd == nil || a.mirrorCmd.Process == nil {
		return
	}
	_ = a.mirrorCmd.Process.Kill()
	a.mirrorCmd = nil
}

// SetFloatingCaptureMirror 设置是否生成采集专用离屏镜像窗口（主进程立即拉起或关闭，失败保持原设置）
func (a *App) SetFloatingCaptureMirror(enabled bool) (types.Settings, error) {
	a.syncFloatingPositionFromDisk()
	a.settingsMu.Lock()
	previous := a.settings
	a.settings.FloatingCaptureMirror = enabled
	next := a.settings
	a.settingsMu.Unlock()
	if err := a.store.SaveSettings(next); err != nil {
		a.settingsMu.Lock()
		a.settings = previous
		a.settingsMu.Unlock()
		return types.Settings{}, err
	}
	if !a.floatingOnly {
		if enabled {
			if err := startCaptureMirrorWindowFn(a); err != nil {
				// 拉起失败回滚内存与磁盘设置，避免设置页显示已开启但实际无镜像窗口
				a.settingsMu.Lock()
				a.settings = previous
				a.settingsMu.Unlock()
				_ = a.store.SaveSettings(previous)
				return types.Settings{}, err
			}
		} else {
			stopCaptureMirrorWindowFn(a)
		}
	}
	return next, nil
}

// captureMirrorGreenScreenEvent 镜像子进程向前端推送绿幕底色开关变化的 Wails 事件名（与前端 settingsConst.ts 一致）
const captureMirrorGreenScreenEvent = "app:capture-mirror-green-screen"

// SetFloatingCaptureMirrorGreenScreen 设置采集镜像是否使用纯绿 #00FF00 键色底（仅落盘与更新内存；镜像子进程看门狗 500ms 内同步给前端切样式）
func (a *App) SetFloatingCaptureMirrorGreenScreen(enabled bool) (types.Settings, error) {
	a.syncFloatingPositionFromDisk()
	a.settingsMu.Lock()
	previous := a.settings
	a.settings.FloatingCaptureMirrorGreenScreen = enabled
	next := a.settings
	a.settingsMu.Unlock()
	if err := a.store.SaveSettings(next); err != nil {
		a.settingsMu.Lock()
		a.settings = previous
		a.settingsMu.Unlock()
		return types.Settings{}, err
	}
	return next, nil
}

// startCaptureMirrorServices 采集镜像子进程启动：先应用隐藏态样式并停靠零像素离屏点，启动单写者门控看门狗（失败由看门狗每拍自愈重试）
func (a *App) startCaptureMirrorServices(ctx context.Context) {
	if err := floating.ConfigureCaptureMirrorWindow(false); err != nil {
		logStartup("ConfigureCaptureMirrorWindow initial err: %v", err)
	}
	a.mirrorGreenScreen.Store(a.currentSettings().FloatingCaptureMirrorGreenScreen)
	go a.watchCaptureMirror(ctx)
	logStartup("startCaptureMirrorServices done")
}

// watchCaptureMirror 采集镜像单写者看门狗：独占镜像样式与位置写入（稳态隐藏、会话租约/门开期间放行 WGC），
// 并以 500ms 节奏守护父进程存活、主进程心跳与绿幕底色设置同步（超时退出避免孤儿离屏窗口）。
func (a *App) watchCaptureMirror(ctx context.Context) {
	// 锁定看门狗 OS 线程：租约互斥体探测与 COM ITaskbarList STA 调用必须在同一 OS 线程完成
	goruntime.LockOSThread()
	defer goruntime.UnlockOSThread()
	ticker := time.NewTicker(captureMirrorWatchInterval)
	defer ticker.Stop()
	var gate *floating.CaptureMirrorGate
	// 后注册的 defer 先执行：先释放 COM/事件句柄（同一线程 CoUninitialize），再解锁 OS 线程
	defer func() { gate.Close() }()
	parentPID := parentProcessID(os.Args[1:])
	lastGreenScreen := a.mirrorGreenScreen.Load()
	tickCount := 0
	for {
		select {
		case <-a.stopSync:
			return
		case <-ticker.C:
			tickCount++
			if (tickCount-1)%captureMirrorHeartbeatCheckTicks == 0 {
				// 主进程被任务管理器强杀时，0.5s 内直接退出镜像，避免残留离屏进程
				if parentPID > 0 && !windowutil.IsProcessAlive(parentPID) {
					logStartup("watchCaptureMirror: parent pid=%d exited, quitting mirror", parentPID)
					quitApp(ctx)
					return
				}
				runtimeState, err := a.store.LoadTimerState()
				if err != nil || runtimeState == nil || time.Now().UnixMilli()-runtimeState.HeartbeatAt > heartbeatTimeoutMs {
					logStartup("watchCaptureMirror: heartbeat timeout, quitting mirror")
					quitApp(ctx)
					return
				}
				// 绿幕底色只改前端 CSS 背景类，不写 Win32 样式，切换不触发 WGC Closed
				if stored, loadErr := a.store.LoadSettings(); loadErr == nil && stored != nil {
					nextGreen := domain.MergeSettings(*stored).FloatingCaptureMirrorGreenScreen
					if nextGreen != lastGreenScreen {
						lastGreenScreen = nextGreen
						a.mirrorGreenScreen.Store(nextGreen)
						runtime.EventsEmit(ctx, captureMirrorGreenScreenEvent, nextGreen)
					}
				}
			}

			nextGate, gateErr := floating.EnsureCaptureMirrorGate(gate)
			gate = nextGate
			// 会话租约存活期持续放行（不受 3s 强关限制）；租约被遗弃立即收门；旧客户端走 3s 兜底
			gateOpen, forceClosed := gate.ResolveOpenState(captureMirrorMaxGateOpenDuration)
			if forceClosed {
				logStartup("watchCaptureMirror: gate force closed (lease abandoned or legacy timeout)")
			}

			cfgErr := floating.ConfigureCaptureMirrorWindow(gateOpen)
			if gateOpen {
				// 仅在放行样式写入且回读确认 TOOLWINDOW 已清除后才应答，确保 GameCast 建项瞬间样式已就绪
				if cfgErr == nil {
					gate.AckOpen()
				}
				// 租约期不改窗口样式避免触发 WGC Closed；用 DeleteTab 仅摘除任务栏按钮消除任务栏图标与缩略图
				if taskErr := gate.SuppressTaskbarButton(); taskErr != nil && tickCount%50 == 0 {
					logStartup("watchCaptureMirror DeleteTab err: %v", taskErr)
				}
			} else {
				gate.ResetAck()
			}
			if (cfgErr != nil || gateErr != nil) && tickCount%50 == 1 {
				logStartup("watchCaptureMirror sync err: gateErr=%v, cfgErr=%v", gateErr, cfgErr)
			}
		}
	}
}

// #endregion
