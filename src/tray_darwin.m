#import <Cocoa/Cocoa.h>

extern void texletTrayCommand(const char *command);

static NSString *appTitle;
static NSImage *texletStatusIcon(void) {
    return [NSImage imageWithSystemSymbolName:@"square.3.layers.3d" accessibilityDescription:appTitle];
}

@interface TeXletStatusMenu : NSObject <NSMenuDelegate>
@property(nonatomic, retain) id clickMonitor;
@property(nonatomic, retain) NSStatusItem *item;
@property(nonatomic, retain) NSMenu *menu;
@property(nonatomic, retain) NSMenuItem *galleryItem;
@end

@implementation TeXletStatusMenu

- (NSMenuItem *)addCommand:(NSString *)command title:(NSString *)title symbol:(NSString *)symbol {
    NSMenuItem *entry = [self.menu addItemWithTitle:title action:@selector(choose:) keyEquivalent:@""];
    entry.target = self;
    entry.representedObject = command;
    entry.image = [NSImage imageWithSystemSymbolName:symbol accessibilityDescription:nil];
    return entry;
}

- (instancetype)init {
    if ((self = [super init])) {
        self.menu = [[[NSMenu alloc] initWithTitle:appTitle] autorelease];
        [self addCommand:@"show" title:@"显示主窗口" symbol:@"macwindow"];
        self.galleryItem = [self addCommand:@"gallery" title:@"组件" symbol:@"list.bullet"];
        [self addCommand:@"settings" title:@"设置" symbol:@"gearshape"];
        [self.menu addItem:NSMenuItem.separatorItem];
        [self addCommand:@"quit" title:[@"退出 " stringByAppendingString:appTitle] symbol:@"power"];
    }
    return self;
}

- (void)install {
    self.item = [NSStatusBar.systemStatusBar statusItemWithLength:NSSquareStatusItemLength];
    NSStatusBarButton *button = self.item.button;
    button.image = texletStatusIcon();
    button.toolTip = appTitle;
    [button setAccessibilityLabel:appTitle];
    button.target = self;
    button.action = @selector(click:);
    [button sendActionOn:NSEventMaskLeftMouseDown | NSEventMaskRightMouseDown];
    // Attach before AppKit handles the press. NSStatusItem then chooses the
    // screen, anchor and highlight, including menu bars on secondary displays.
    self.menu.delegate = self;
    NSStatusItem *item = self.item;
    NSMenu *menu = self.menu;
    self.clickMonitor = [NSEvent addLocalMonitorForEventsMatchingMask:
        (NSEventMaskLeftMouseDown | NSEventMaskRightMouseDown) handler:^NSEvent *(NSEvent *event) {
        if (event.window == button.window && event.window != nil) {
            BOOL context = event.type == NSEventTypeRightMouseDown ||
                (event.modifierFlags & NSEventModifierFlagControl);
            item.menu = context ? menu : nil;
        }
        return event;
    }];
    [NSNotificationCenter.defaultCenter addObserver:self selector:@selector(remove:)
        name:NSApplicationWillTerminateNotification object:nil];
}

- (void)click:(NSStatusBarButton *)sender {
    texletTrayCommand("show");
}

- (void)menuDidClose:(NSMenu *)menu {
    self.item.menu = nil;
}

- (void)choose:(NSMenuItem *)sender {
    texletTrayCommand([sender.representedObject UTF8String]);
}

- (void)remove:(NSNotification *)notification {
    [NSNotificationCenter.defaultCenter removeObserver:self];
    if (self.clickMonitor) [NSEvent removeMonitor:self.clickMonitor];
    self.clickMonitor = nil;
    self.menu.delegate = nil;
    self.item.menu = nil;
    if (self.item) [NSStatusBar.systemStatusBar removeStatusItem:self.item];
    self.item = nil;
}

- (void)dealloc {
    [_clickMonitor release];
    [_item release];
    [_menu release];
    [_galleryItem release];
    [super dealloc];
}
@end

// NSStatusBarButton does not retain its target. Keep one controller for the app lifetime.
static TeXletStatusMenu *statusMenu;

void installTeXletTray(const char *title) {
    if (statusMenu) return;
    appTitle = [[NSString alloc] initWithUTF8String:title];
    statusMenu = [[TeXletStatusMenu alloc] init];
    [statusMenu install];
}
