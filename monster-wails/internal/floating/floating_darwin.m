#import "floating_darwin.h"
#import <Cocoa/Cocoa.h>
#import <dispatch/dispatch.h>

void setFloatingClickThrough(bool enabled) {
	dispatch_async(dispatch_get_main_queue(), ^{
		for (NSWindow *window in [NSApplication sharedApplication].windows) {
			if ((window.styleMask & NSWindowStyleMaskBorderless) != 0) {
				[window setIgnoresMouseEvents:enabled ? YES : NO];
			}
		}
	});
}

void configureFloatingWindow(void) {
	dispatch_async(dispatch_get_main_queue(), ^{
		[NSApplication sharedApplication].activationPolicy = NSApplicationActivationPolicyAccessory;
		for (NSWindow *window in [NSApplication sharedApplication].windows) {
			if ((window.styleMask & NSWindowStyleMaskBorderless) != 0) {
				window.opaque = NO;
				window.backgroundColor = [NSColor clearColor];
				window.hasShadow = NO;
				window.collectionBehavior = NSWindowCollectionBehaviorCanJoinAllSpaces | NSWindowCollectionBehaviorFullScreenAuxiliary;
			}
		}
	});
}
