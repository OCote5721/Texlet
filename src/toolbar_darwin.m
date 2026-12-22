#import <Cocoa/Cocoa.h>
#import <objc/runtime.h>
extern void texletNavigate(int);

@interface TeXletToolbar : NSObject <NSToolbarDelegate>
@property(nonatomic,retain) NSSegmentedControl *tabs;
@property(nonatomic,retain) NSMenuToolbarItem *more;
@end

@implementation TeXletToolbar
- (void)dealloc {
    [_tabs release];
    [_more release];
    [super dealloc];
}
- (NSArray *)toolbarDefaultItemIdentifiers:(NSToolbar *)toolbar {
    return @[NSToolbarFlexibleSpaceItemIdentifier, @"tabs", NSToolbarFlexibleSpaceItemIdentifier, @"more"];
}
- (NSArray *)toolbarAllowedItemIdentifiers:(NSToolbar *)toolbar {
    return [self toolbarDefaultItemIdentifiers:toolbar];
}
- (void)selectTab:(NSSegmentedControl *)sender { texletNavigate((int)sender.selectedSegment); }
- (void)navigate:(id)sender { texletNavigate((int)[sender tag]); }
- (NSToolbarItem *)toolbar:(NSToolbar *)toolbar itemForItemIdentifier:(NSString *)name willBeInsertedIntoToolbar:(BOOL)insert {
    if ([name isEqual:@"more"]) {
        self.more = [[[NSMenuToolbarItem alloc] initWithItemIdentifier:name] autorelease];
        _more.label = _more.toolTip = @"更多";
        _more.image = [NSImage imageWithSystemSymbolName:@"ellipsis.circle" accessibilityDescription:@"更多"];
        _more.autovalidates = NO;
        _more.showsIndicator = YES;
        NSMenu *menu = [[[NSMenu alloc] initWithTitle:@"更多"] autorelease];
        for (NSString *label in @[@"关于", @"退出"]) {
            NSMenuItem *entry = [menu addItemWithTitle:label action:@selector(navigate:) keyEquivalent:@""];
            entry.target = self;
            entry.tag = 2 + menu.numberOfItems;
            entry.image = [NSImage imageWithSystemSymbolName:entry.tag == 3 ? @"info.circle" : @"power" accessibilityDescription:label];
        }
        _more.menu = menu;
        return _more;
    }
    NSToolbarItem *item = [[[NSToolbarItem alloc] initWithItemIdentifier:name] autorelease];
    item.autovalidates = NO;
    if ([name isEqual:@"tabs"]) {
        self.tabs = [NSSegmentedControl segmentedControlWithLabels:@[@"主页", @"组件", @"设置"] trackingMode:NSSegmentSwitchTrackingSelectOne target:self action:@selector(selectTab:)];
        _tabs.controlSize = NSControlSizeLarge;
        _tabs.segmentDistribution = NSSegmentDistributionFillEqually;
        [_tabs.widthAnchor constraintEqualToConstant:219].active = YES;
        item.label = @"主导航";
        item.view = _tabs;
    }
    return item;
}
@end

bool updateTeXletToolbar(void *ptr, int tab, bool modal, int theme) {
    if (@available(macOS 26.0, *)) {
        NSWindow *window = (NSWindow *)ptr;
        if (!window) return false;
        static char key;
        TeXletToolbar *owner = objc_getAssociatedObject(window, &key);
        if (!owner) {
            owner = [[[TeXletToolbar alloc] init] autorelease];
            objc_setAssociatedObject(window, &key, owner, OBJC_ASSOCIATION_RETAIN_NONATOMIC);
            NSToolbar *bar = [[[NSToolbar alloc] initWithIdentifier:@"TeXlet.Main"] autorelease];
            bar.delegate = owner;
            bar.displayMode = NSToolbarDisplayModeIconOnly;
            bar.centeredItemIdentifiers = [NSSet setWithObject:@"tabs"];
            window.toolbarStyle = NSWindowToolbarStyleUnified;
            window.toolbar = bar;
            bar.visible = YES;
        }
        window.appearance = theme ? [NSAppearance appearanceNamed:theme == 2 ? NSAppearanceNameDarkAqua : NSAppearanceNameAqua] : nil;
        owner.tabs.selectedSegment = tab >= 0 && tab < 3 ? tab : -1;
        owner.tabs.enabled = owner.more.enabled = !modal;
        return owner.tabs && owner.more;
    }
    return false;
}
