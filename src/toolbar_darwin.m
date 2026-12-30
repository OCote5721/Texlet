#import <Cocoa/Cocoa.h>

extern void texletCompletionChanged(uintptr_t handle, int enabled);
extern void texletOpenHistory(uintptr_t handle);
extern void texletReleaseTitleActions(uintptr_t handle);

// AppKit owns the accessory and its Go callback for the lifetime of the editor.
@interface TeXletTitlebar : NSTitlebarAccessoryViewController
@property(nonatomic) uintptr_t actionsHandle;
@property(nonatomic, assign) NSButton *completion;
@property(nonatomic, assign) NSButton *history;
- (void)showCompletion:(BOOL)enabled;
@end

@implementation TeXletTitlebar
- (void)dealloc {
    if (_actionsHandle) texletReleaseTitleActions(_actionsHandle);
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
    NSView *slot = [[[NSView alloc] initWithFrame:NSMakeRect(0, 0, 96, 24)] autorelease];
    self.completion = [self buttonWithSymbol:@"text.alignleft" label:@"自动补全" x:0 action:@selector(toggleCompletion:)];
    self.completion.buttonType = NSButtonTypeToggle;
    [(NSButtonCell *)self.completion.cell setShowsStateBy:NSContentsCellMask];
    [slot addSubview:self.completion];

    NSButton *history = [self buttonWithSymbol:@"clock.arrow.circlepath" label:@"历史记录与收藏库" x:30 action:@selector(openHistory:)];
    self.history = history;
    [slot addSubview:history];

    NSButton *pin = [self buttonWithSymbol:@"pin" label:@"置顶此窗口" x:60 action:@selector(togglePin:)];
    pin.buttonType = NSButtonTypeToggle;
    [(NSButtonCell *)pin.cell setShowsStateBy:NSContentsCellMask];
    [slot addSubview:pin];
    self.view = slot;
}

- (void)styleToggle:(NSButton *)button enabled:(BOOL)enabled points:(CGFloat)points {
    NSColor *tint = enabled ? NSColor.systemBlueColor : NSColor.secondaryLabelColor;
    NSImageSymbolConfiguration *size = [NSImageSymbolConfiguration configurationWithPointSize:points weight:NSFontWeightMedium];
    NSImageSymbolConfiguration *palette = [NSImageSymbolConfiguration configurationWithPaletteColors:@[tint]];
    button.symbolConfiguration = [size configurationByApplyingConfiguration:palette];
    button.contentTintColor = tint;
}

- (void)showCompletion:(BOOL)enabled {
    NSButton *button = self.completion;
    button.state = enabled ? NSControlStateValueOn : NSControlStateValueOff;
    [self styleToggle:button enabled:enabled points:14];
    button.image = [NSImage imageWithSystemSymbolName:enabled ? @"text.badge.checkmark" : @"text.badge.minus"
                              accessibilityDescription:nil] ?: [NSImage imageWithSystemSymbolName:@"text.alignleft" accessibilityDescription:nil];
    button.toolTip = enabled ? @"关闭此窗口的自动补全" : @"开启此窗口的自动补全（手动补全 ⌘J）";
}

- (void)toggleCompletion:(NSButton *)button {
    BOOL enabled = button.state == NSControlStateValueOn;
    [self showCompletion:enabled];
    texletCompletionChanged(self.actionsHandle, enabled);
}

- (void)openHistory:(id)sender {
    texletOpenHistory(self.actionsHandle);
}

- (void)togglePin:(NSButton *)button {
    BOOL on = button.state == NSControlStateValueOn;
    button.window.level = on ? NSFloatingWindowLevel : NSNormalWindowLevel;
    [self styleToggle:button enabled:on points:13];
    button.image = [NSImage imageWithSystemSymbolName:on ? @"pin.fill" : @"pin" accessibilityDescription:nil];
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
void restoreTeXletFrame(void *ptr, int x, int y, int width, int height, uintptr_t actionsHandle, int completion) {
    NSWindow *window = (NSWindow *)ptr;
    [window setFrame:NSMakeRect(x, y, width, height) display:YES];
    TeXletTitlebar *tools = [[[TeXletTitlebar alloc] init] autorelease];
    tools.actionsHandle = actionsHandle;
    tools.layoutAttribute = NSLayoutAttributeRight;
    [window addTitlebarAccessoryViewController:tools];
    [tools showCompletion:completion];
}

void teXletSetCompletion(void *ptr, int enabled) {
    NSWindow *window = (NSWindow *)ptr;
    for (NSTitlebarAccessoryViewController *item in window.titlebarAccessoryViewControllers) {
        if ([item isKindOfClass:TeXletTitlebar.class]) [(TeXletTitlebar *)item showCompletion:enabled];
    }
}

void teXletHistoryKey(void *ptr, int modifier, char key) {
    NSWindow *window = (NSWindow *)ptr;
    for (NSTitlebarAccessoryViewController *item in window.titlebarAccessoryViewControllers) {
        if ([item isKindOfClass:TeXletTitlebar.class]) {
            ((TeXletTitlebar *)item).history.toolTip = !key ? @"历史记录与收藏库" : [NSString stringWithFormat:@"历史记录与收藏库  ⌘%@%c", modifier==3 ? @"⌥⇧" : modifier==2 ? @"⌥" : modifier==1 ? @"⇧" : @"", key];
        }
    }
}
