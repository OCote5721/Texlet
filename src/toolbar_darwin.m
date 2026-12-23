#import <Cocoa/Cocoa.h>

// AppKit owns the accessory for the lifetime of its editor window.
@interface TeXletPin : NSTitlebarAccessoryViewController
@end

@implementation TeXletPin
- (void)loadView {
    NSView *slot = [[[NSView alloc] initWithFrame:NSMakeRect(0, 0, 36, 24)] autorelease];
    NSButton *button = [NSButton buttonWithImage:[NSImage imageWithSystemSymbolName:@"pin" accessibilityDescription:nil]
                                         target:self action:@selector(togglePin:)];
    button.frame = NSMakeRect(0, 0, 26, 24);
    button.autoresizingMask = NSViewMinYMargin | NSViewMaxYMargin;
    button.bordered = NO;
    button.buttonType = NSButtonTypeToggle;
    button.alternateImage = [NSImage imageWithSystemSymbolName:@"pin.fill" accessibilityDescription:nil];
    [(NSButtonCell *)button.cell setShowsStateBy:NSContentsCellMask];
    button.symbolConfiguration = [NSImageSymbolConfiguration configurationWithPointSize:13 weight:NSFontWeightMedium];
    button.contentTintColor = NSColor.secondaryLabelColor;
    button.toolTip = @"置顶此窗口";
    [button setAccessibilityLabel:@"置顶此窗口"];
    [slot addSubview:button];
    self.view = slot;
}

- (void)togglePin:(NSButton *)button {
    BOOL on = button.state == NSControlStateValueOn;
    button.window.level = on ? NSFloatingWindowLevel : NSNormalWindowLevel;
    button.contentTintColor = on ? NSColor.controlAccentColor : NSColor.secondaryLabelColor;
    button.toolTip = on ? @"取消置顶" : @"置顶此窗口";
}
@end

CGRect teXletPinnedFrame(void *ptr) {
    NSWindow *window = (NSWindow *)ptr;
    if (window.visible && !window.miniaturized && window.level == NSFloatingWindowLevel) return window.frame;
    return CGRectZero;
}

CGRect teXletWorkArea(void *ptr) {
    NSWindow *window = (NSWindow *)ptr;
    return (window.screen ?: NSScreen.mainScreen).visibleFrame;
}

// Resigning key returns settings to its normal level, including on app deactivation.
void syncTeXletPreferencesLevel(void *ptr, int hasPins) {
    NSWindow *prefs = (NSWindow *)ptr;
    if (prefs.keyWindow && hasPins) {
        prefs.level = NSFloatingWindowLevel;
        [prefs orderFront:nil];
    } else {
        prefs.level = NSNormalWindowLevel;
    }
}

void applyTeXletTheme(void *ptr, int theme) {
    NSWindow *window = (NSWindow *)ptr;
    window.appearance = theme ? [NSAppearance appearanceNamed:
        theme == 2 ? NSAppearanceNameDarkAqua : NSAppearanceNameAqua] : nil;
}

// Wails creates an AppKit content rect but reports the outer frame on resize.
void restoreTeXletFrame(void *ptr, int x, int y, int width, int height) {
    NSWindow *window = (NSWindow *)ptr;
    if (!window) return;
    [window setFrame:NSMakeRect(x, y, width, height) display:YES];
    TeXletPin *pin = [[[TeXletPin alloc] init] autorelease];
    pin.layoutAttribute = NSLayoutAttributeRight;
    [window addTitlebarAccessoryViewController:pin];
}
