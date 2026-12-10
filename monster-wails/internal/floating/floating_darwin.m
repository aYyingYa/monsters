#import "floating_darwin.h"
#import <Cocoa/Cocoa.h>
#import <dispatch/dispatch.h>

// NSWindowStyleMaskBorderless 值为 0，不能用按位与非零判断，应以不含 Titled 样式为准
int isFloatingWindowStyleMask(unsigned long styleMask) {
	return (styleMask & NSWindowStyleMaskTitled) == 0 ? 1 : 0;
}

int setFloatingClickThrough(bool enabled) {
	__block int matched = 0;
	void (^apply)(void) = ^{
		for (NSWindow *window in [NSApplication sharedApplication].windows) {
			if (isFloatingWindowStyleMask(window.styleMask)) {
				[window setIgnoresMouseEvents:enabled ? YES : NO];
				matched += 1;
			}
		}
	};
	if ([NSThread isMainThread]) {
		apply();
	} else {
		dispatch_sync(dispatch_get_main_queue(), apply);
	}
	return matched;
}

void configureFloatingWindow(void) {
	dispatch_async(dispatch_get_main_queue(), ^{
		[NSApplication sharedApplication].activationPolicy = NSApplicationActivationPolicyAccessory;
		for (NSWindow *window in [NSApplication sharedApplication].windows) {
			if (isFloatingWindowStyleMask(window.styleMask)) {
				window.opaque = NO;
				window.backgroundColor = [NSColor clearColor];
				window.hasShadow = NO;
				window.collectionBehavior = NSWindowCollectionBehaviorCanJoinAllSpaces | NSWindowCollectionBehaviorFullScreenAuxiliary;
			}
		}
	});
}
