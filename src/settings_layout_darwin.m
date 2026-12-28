#import <Cocoa/Cocoa.h>
#import <objc/runtime.h>

extern void texletSettingsSelected(uintptr_t handle, int index);
extern void texletReleaseSettings(uintptr_t handle);

extern void texletShortcutPressed(uintptr_t handle, int session, const char *key, int shift, int option);
static char settingsBarKey;

@interface TeXletSettingsBar : NSObject<NSToolbarDelegate>
@property(nonatomic, copy) NSArray<NSString *> *labels;
@property(nonatomic) uintptr_t handle;
@property(nonatomic, assign) id shortcutMonitor;
- (void)stopRecording;
@end

@implementation TeXletSettingsBar
- (void)stopRecording {
    if (_shortcutMonitor) [NSEvent removeMonitor:_shortcutMonitor];
    _shortcutMonitor = nil;
}

- (void)didResignKey:(NSNotification *)notification {
    [self stopRecording];
}

- (void)dealloc {
    [self stopRecording];
    [NSNotificationCenter.defaultCenter removeObserver:self];
    if (_handle) texletReleaseSettings(_handle);
    [_labels release];
    [super dealloc];
}

- (NSArray *)toolbarAllowedItemIdentifiers:(NSToolbar *)toolbar { return self.labels; }
- (NSArray *)toolbarDefaultItemIdentifiers:(NSToolbar *)toolbar { return self.labels; }
- (NSArray *)toolbarSelectableItemIdentifiers:(NSToolbar *)toolbar { return self.labels; }

- (NSToolbarItem *)toolbar:(NSToolbar *)toolbar itemForItemIdentifier:(NSString *)name
 willBeInsertedIntoToolbar:(BOOL)insert {
    NSDictionary *icons = @{@"常规": @"gearshape", @"外观": @"circle.lefthalf.filled",
        @"编辑": @"textformat", @"模板": @"doc.on.doc", @"编译": @"hammer",
        @"快捷键": @"keyboard", @"导出": @"square.and.arrow.up", @"历史": @"clock.arrow.circlepath", @"关于": @"info.circle"};
    NSToolbarItem *item = [[[NSToolbarItem alloc] initWithItemIdentifier:name] autorelease];
    item.label = item.paletteLabel = name;
    item.image = [NSImage imageWithSystemSymbolName:icons[name] ?: @"slider.horizontal.3"
                           accessibilityDescription:name];
    item.target = self;
    item.action = @selector(selectPane:);
    return item;
}

- (void)selectPane:(NSToolbarItem *)item {
    [self stopRecording];
    NSUInteger i = [self.labels indexOfObject:item.itemIdentifier];
    if (i != NSNotFound) texletSettingsSelected(self.handle, (int)i);
}
@end

// 0 = use web navigation, 1 = reused, 2 = installed and owns the callback.
int texletSettingsLayout(void *ptr, const char *json, int index, int height, uintptr_t handle) {
    NSWindow *window = (NSWindow *)ptr;
    if (!window) return 0;
    TeXletSettingsBar *delegate = objc_getAssociatedObject(window, &settingsBarKey);
    BOOL install = !delegate;
    if (install) {
        NSData *data = [NSData dataWithBytes:json length:strlen(json)];
        NSArray *labels = [NSJSONSerialization JSONObjectWithData:data options:0 error:nil];
        if (!labels.count) return 0;
        delegate = [[[TeXletSettingsBar alloc] init] autorelease];
        delegate.labels = labels;
        delegate.handle = handle;
        [NSNotificationCenter.defaultCenter addObserver:delegate selector:@selector(didResignKey:)
             name:NSWindowDidResignKeyNotification object:window];
        objc_setAssociatedObject(window, &settingsBarKey, delegate, OBJC_ASSOCIATION_RETAIN_NONATOMIC);
        NSToolbar *bar = [[[NSToolbar alloc] initWithIdentifier:@"TeXletSettings"] autorelease];
        bar.delegate = delegate;
        bar.displayMode = NSToolbarDisplayModeIconAndLabel;
        window.toolbarStyle = NSWindowToolbarStyleExpanded;
        if (@available(macOS 13.0, *)) bar.centeredItemIdentifiers = [NSSet setWithArray:labels];
        window.toolbar = bar;
        window.showsToolbarButton = NO;
    }
    if (index < delegate.labels.count) window.toolbar.selectedItemIdentifier = delegate.labels[index];
    // Anchor the upper edge, preserving the width and allowing scrolling on short displays.
    if (!(window.styleMask & NSWindowStyleMaskFullScreen) && !window.inLiveResize) {
        NSRect frame = window.frame;
        NSRect screen = (window.screen ?: NSScreen.mainScreen).visibleFrame;
        CGFloat chrome = NSHeight(frame) - NSHeight(window.contentView.frame);
        CGFloat target = MIN(NSHeight(screen), MAX(window.minSize.height, height + chrome));
        CGFloat top = MIN(NSMaxY(screen), NSMaxY(frame));
        frame.origin.y = MAX(NSMinY(screen), top - target);
        frame.size.height = target;
        BOOL animate = window.visible && !NSWorkspace.sharedWorkspace.accessibilityDisplayShouldReduceMotion;
        if (!NSEqualRects(window.frame, frame)) [window setFrame:frame display:YES animate:animate];
    }
    return install ? 2 : 1;
}

// AppKit consumes menu equivalents before WKWebView can preventDefault.
// Listen only to Command combinations in the focused settings window.
int texletRecordShortcut(void *ptr, int session) {
    NSWindow *window = (NSWindow *)ptr;
    TeXletSettingsBar *bar = objc_getAssociatedObject(window, &settingsBarKey);
    [bar stopRecording];
    if (!session) return 1;
    if (!bar || !window.isKeyWindow || !window.isVisible) return 0;
    uintptr_t handle = bar.handle;
    NSInteger number = window.windowNumber;
    bar.shortcutMonitor = [NSEvent addLocalMonitorForEventsMatchingMask:NSEventMaskKeyDown
        handler:^NSEvent *(NSEvent *event) {
            NSEventModifierFlags flags = event.modifierFlags;
            if (event.windowNumber != number || NSApp.keyWindow.windowNumber != number ||
                !(flags & NSEventModifierFlagCommand)) return event;
            if (!event.isARepeat) {
                NSString *key = event.charactersIgnoringModifiers.lowercaseString;
                if (flags & NSEventModifierFlagControl || key.length != 1)
                    key = @"";
                else if (event.keyCode == 36 || event.keyCode == 76) key = @"Enter";
                texletShortcutPressed(handle, session, key.UTF8String, !!(flags & NSEventModifierFlagShift), !!(flags & NSEventModifierFlagOption));
            }
            return nil;
        }];
    return bar.shortcutMonitor != nil;
}
