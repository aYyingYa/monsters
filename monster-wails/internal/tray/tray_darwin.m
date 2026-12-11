#import "tray_darwin.h"
#import <Cocoa/Cocoa.h>
#import <dispatch/dispatch.h>

// cgo 导出的 Go 回调
extern void goTrayShow(void);
extern void goTrayQuit(void);

@interface MonsterTrayTarget : NSObject
- (void)onShow:(id)sender;
- (void)onQuit:(id)sender;
@end

@implementation MonsterTrayTarget
- (void)onShow:(id)sender {
	goTrayShow();
}
- (void)onQuit:(id)sender {
	goTrayQuit();
}
@end

static NSStatusItem *monsterStatusItem = nil;
static MonsterTrayTarget *monsterTrayTarget = nil;

void startNativeTray(const void *pngBytes, int pngLen) {
	NSData *data = [NSData dataWithBytes:pngBytes length:(NSUInteger)pngLen];
	dispatch_async(dispatch_get_main_queue(), ^{
		if (monsterStatusItem != nil) {
			return;
		}
		monsterTrayTarget = [[MonsterTrayTarget alloc] init];
		monsterStatusItem = [[NSStatusBar systemStatusBar] statusItemWithLength:NSSquareStatusItemLength];
		NSImage *image = [[NSImage alloc] initWithData:data];
		if (image != nil) {
			image.template = YES;
			image.size = NSMakeSize(18, 18);
			monsterStatusItem.button.image = image;
		} else {
			monsterStatusItem.button.title = @"M";
		}
		monsterStatusItem.button.toolTip = @"Monster 怪物计数器";

		NSMenu *menu = [[NSMenu alloc] init];
		NSMenuItem *showItem = [[NSMenuItem alloc] initWithTitle:@"显示主窗口" action:@selector(onShow:) keyEquivalent:@""];
		showItem.target = monsterTrayTarget;
		NSMenuItem *quitItem = [[NSMenuItem alloc] initWithTitle:@"退出 Monster" action:@selector(onQuit:) keyEquivalent:@"q"];
		quitItem.target = monsterTrayTarget;
		[menu addItem:showItem];
		[menu addItem:[NSMenuItem separatorItem]];
		[menu addItem:quitItem];
		monsterStatusItem.menu = menu;
	});
}

void stopNativeTray(void) {
	dispatch_async(dispatch_get_main_queue(), ^{
		if (monsterStatusItem != nil) {
			[[NSStatusBar systemStatusBar] removeStatusItem:monsterStatusItem];
			monsterStatusItem = nil;
			monsterTrayTarget = nil;
		}
	});
}
