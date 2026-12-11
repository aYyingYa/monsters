#import "windowutil_darwin.h"
#import <Cocoa/Cocoa.h>
#import <objc/runtime.h>

// cgo 导出的 Go 回调
extern void goMainWindowCloseRequested(void);
extern void goMainWindowReopenRequested(void);

// 接管窗口关闭按钮（红灯 / Cmd+W）：交由 Go 侧按关闭行为配置处理，不再走 Wails 的 "Q" 退出消息
static BOOL hookedWindowShouldClose(id self, SEL _cmd, NSWindow *sender) {
    goMainWindowCloseRequested();
    return NO;
}

// 接管 Dock 图标点击唤回：无主窗口可见时通知 Go 侧恢复主窗口
static BOOL hookedShouldHandleReopen(id self, SEL _cmd, NSApplication *application, BOOL hasVisibleWindows) {
    if (!hasVisibleWindows) {
        goMainWindowReopenRequested();
    }
    return YES;
}

int installMainWindowHooks(void) {
    Class delegateClass = NSClassFromString(@"WindowDelegate");
    if (delegateClass == Nil) {
        return 0;
    }
    Method closeMethod = class_getInstanceMethod(delegateClass, @selector(windowShouldClose:));
    if (closeMethod == NULL) {
        return 0;
    }
    method_setImplementation(closeMethod, (IMP)hookedWindowShouldClose);

    Class appDelegateClass = NSClassFromString(@"AppDelegate");
    if (appDelegateClass != Nil) {
        SEL reopenSelector = @selector(applicationShouldHandleReopen:hasVisibleWindows:);
        Method reopenMethod = class_getInstanceMethod(appDelegateClass, reopenSelector);
        if (reopenMethod != NULL) {
            method_setImplementation(reopenMethod, (IMP)hookedShouldHandleReopen);
        } else {
            char typeEncoding[16];
            snprintf(typeEncoding, sizeof(typeEncoding), "%s@:@%s", @encode(BOOL), @encode(BOOL));
            class_addMethod(appDelegateClass, reopenSelector, (IMP)hookedShouldHandleReopen, typeEncoding);
        }
    }
    return 1;
}
