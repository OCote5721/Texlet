#import <Cocoa/Cocoa.h>

extern void texletOpenHistory(uintptr_t handle);
extern void texletReleaseHistory(uintptr_t handle);

// AppKit owns the accessory and its Go callback for the lifetime of the editor.
@interface TeXletTitlebar : NSTitlebarAccessoryViewController
@property(nonatomic) uintptr_t historyHandle;
@end

@implementation TeXletTitlebar
- (void)dealloc {
    if (_historyHandle) texletReleaseHistory(_historyHandle);
    [super dealloc];
}

- (NSButton *)buttonWithSymbol:(NSString *)symbol label:(NSString *)label x:(CGFloat)x action:(SEL)action {
    NSImage *image = [NSImage imageWithSystemSymbolName:symbol accessibilityDescription:nil];
    NSButton *button = [NSButton buttonWithImage:image target:self action:action];
    button.frame = NSMakeRect(x, 0, 26, 24);
    button.autoresizingMask = NSViewMinYMargin | NSViewMaxYMargin;
    button.bezelStyle = NSBezelStyleAccessoryBar;
    button.showsBorderOnlyWhileMouseInside = YES;
    button.symbolConfiguration = [NSImageSymbolConfiguration configurationWithPointSize:13 weight:NSFontWeightMedium];
    button.contentTintColor = NSColor.secondaryLabelColor;
    button.toolTip = label;
    [button setAccessibilityLabel:label];
    return button;
}

- (void)loadView {
    NSView *slot = [[[NSView alloc] initWithFrame:NSMakeRect(0, 0, 66, 24)] autorelease];
    NSButton *history = [self buttonWithSymbol:@"clock.arrow.circlepath" label:@"历史记录" x:0 action:@selector(openHistory:)];
    history.toolTip = @"历史记录  ⌘⇧H";
    [slot addSubview:history];

    NSButton *pin = [self buttonWithSymbol:@"pin" label:@"置顶此窗口" x:30 action:@selector(togglePin:)];
    pin.buttonType = NSButtonTypeToggle;
    pin.alternateImage = [NSImage imageWithSystemSymbolName:@"pin.fill" accessibilityDescription:nil];
    [(NSButtonCell *)pin.cell setShowsStateBy:NSContentsCellMask];
    [slot addSubview:pin];
    self.view = slot;
}

- (void)openHistory:(id)sender {
    texletOpenHistory(self.historyHandle);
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
void restoreTeXletFrame(void *ptr, int x, int y, int width, int height, uintptr_t historyHandle) {
    NSWindow *window = (NSWindow *)ptr;
    [window setFrame:NSMakeRect(x, y, width, height) display:YES];
    TeXletTitlebar *tools = [[[TeXletTitlebar alloc] init] autorelease];
    tools.historyHandle = historyHandle;
    tools.layoutAttribute = NSLayoutAttributeRight;
    [window addTitlebarAccessoryViewController:tools];
}
