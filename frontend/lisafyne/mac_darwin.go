package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework Foundation -framework AppKit

#import <Foundation/Foundation.h>
#import <AppKit/AppKit.h>
#include <stdlib.h>

// Out of its bundle, as with go run, a program is called as its file. The menu
// of the application takes its name from here when it is made.
static void nameTheApplication(const char *name) {
	@autoreleasepool {
		@try {
			NSString *izlisa = [NSString stringWithUTF8String:name];
			NSMutableDictionary *info = (NSMutableDictionary *)[[NSBundle mainBundle] infoDictionary];
			if (info != nil && [info objectForKey:@"CFBundleName"] == nil) {
				[info setObject:izlisa forKey:@"CFBundleName"];
				[[NSProcessInfo processInfo] setProcessName:izlisa];
			}
		} @catch (NSException *e) {
			NSLog(@"The application keeps the name of its file: %@", e);
		}
	}
}

static NSString *aboutTitle;

// IzlisaAbout opens the About of the window in front, that of its own menu
@interface IzlisaAbout : NSObject
+ (void)open:(id)sender;
@end

@implementation IzlisaAbout
+ (void)open:(id)sender {
	for (NSMenuItem *top in [[NSApp mainMenu] itemArray]) {
		for (NSMenuItem *item in [[top submenu] itemArray]) {
			if ([item target] != (id)[IzlisaAbout class] && [[item title] isEqualToString:aboutTitle]) {
				[NSApp sendAction:[item action] to:[item target] from:item];
				return;
			}
		}
	}
	[NSApp orderFrontStandardAboutPanel:sender];
}
@end

static void placeTheAbout(const char *title) {
	NSString *about = [[NSString alloc] initWithUTF8String:title];
	dispatch_async(dispatch_get_main_queue(), ^{
		aboutTitle = about;
		NSArray *tops = [[NSApp mainMenu] itemArray];
		if ([tops count] == 0) {
			return;
		}
		for (NSMenuItem *item in [[[tops objectAtIndex:0] submenu] itemArray]) {
			if ([item action] == @selector(orderFrontStandardAboutPanel:)) {
				[item setTitle:about];
				[item setTarget:[IzlisaAbout class]];
				[item setAction:@selector(open:)];
				return;
			}
		}
	});
}
*/
import "C"

import "unsafe"

// nameApplication is for the menu of the application to be of izlisa, and not of
// the file of the program. It has to be before the menu is made.
func nameApplication() {
	name := C.CString("izlisa")
	defer C.free(unsafe.Pointer(name))
	C.nameTheApplication(name)
}

/*
placeAbout has the About in the menu of the application, which is of the system
and tells next to nothing, open that of izlisa. Fyne would do it for an item
called just About, but it loses its place with more than one window.
*/
func placeAbout() {
	title := C.CString(aboutLabel)
	defer C.free(unsafe.Pointer(title))
	C.placeTheAbout(title)
}
