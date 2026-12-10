#import "floating_darwin.h"
#import <Cocoa/Cocoa.h>
#import <dispatch/dispatch.h>
#import <math.h>

// NSWindowStyleMaskBorderless 值为 0，不能用按位与非零判断，应以不含 Titled 样式为准
int isFloatingWindowStyleMask(unsigned long styleMask) {
	return (styleMask & NSWindowStyleMaskTitled) == 0 ? 1 : 0;
}

static NSWindow *findFloatingWindow(void) {
	for (NSWindow *window in [NSApplication sharedApplication].windows) {
		if (isFloatingWindowStyleMask(window.styleMask)) {
			return window;
		}
	}
	return nil;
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
				// IgnoresCycle：不参与 Cmd+Tab / 系统窗口循环
				window.collectionBehavior = NSWindowCollectionBehaviorCanJoinAllSpaces | NSWindowCollectionBehaviorFullScreenAuxiliary | NSWindowCollectionBehaviorIgnoresCycle;
			}
		}
	});
}

int getFloatingWindowPosition(int *x, int *y) {
	__block int result = 0;
	void (^readPos)(void) = ^{
		NSWindow *window = findFloatingWindow();
		NSScreen *primary = [NSScreen screens].firstObject;
		if (window == nil || primary == nil) {
			return;
		}
		NSRect frame = window.frame;
		NSRect primaryFrame = primary.frame;
		*x = (int)lround(frame.origin.x - primaryFrame.origin.x);
		*y = (int)lround(NSMaxY(primaryFrame) - NSMaxY(frame));
		result = 1;
	};
	if ([NSThread isMainThread]) {
		readPos();
	} else {
		dispatch_sync(dispatch_get_main_queue(), readPos);
	}
	return result;
}

int setFloatingWindowPosition(int x, int y) {
	__block int result = 0;
	void (^writePos)(void) = ^{
		NSWindow *window = findFloatingWindow();
		NSScreen *primary = [NSScreen screens].firstObject;
		if (window == nil || primary == nil) {
			return;
		}
		NSRect primaryFrame = primary.frame;
		NSPoint origin;
		origin.x = primaryFrame.origin.x + x;
		origin.y = NSMaxY(primaryFrame) - window.frame.size.height - y;
		[window setFrameOrigin:origin];
		result = 1;
	};
	if ([NSThread isMainThread]) {
		writePos();
	} else {
		dispatch_sync(dispatch_get_main_queue(), writePos);
	}
	return result;
}

int centerFloatingWindow(void) {
	__block int result = 0;
	void (^centerWindow)(void) = ^{
		NSWindow *window = findFloatingWindow();
		if (window == nil) {
			return;
		}
		[window center];
		result = 1;
	};
	if ([NSThread isMainThread]) {
		centerWindow();
	} else {
		dispatch_sync(dispatch_get_main_queue(), centerWindow);
	}
	return result;
}
