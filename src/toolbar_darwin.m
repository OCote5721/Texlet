#import <Cocoa/Cocoa.h>

void applyTeXletTheme(void *ptr, int theme) {
    NSWindow *window = (NSWindow *)ptr;
    window.appearance = theme ? [NSAppearance appearanceNamed:
        theme == 2 ? NSAppearanceNameDarkAqua : NSAppearanceNameAqua] : nil;
}

// Wails creates an AppKit content rect but reports the outer frame on resize.
void restoreTeXletFrame(void *ptr, int width, int height, int offset) {
    NSWindow *window = (NSWindow *)ptr;
    if (!window) return;
    NSRect work = (window.screen ?: NSScreen.mainScreen).visibleFrame;
    NSRect frame = NSMakeRect(0, 0, MIN(width, work.size.width), MIN(height, work.size.height));
    frame.origin.x = MIN(NSMaxX(work) - frame.size.width, round(NSMidX(work) - frame.size.width / 2) + offset);
    frame.origin.y = MAX(NSMinY(work), round(NSMidY(work) - frame.size.height / 2) - offset);
    [window setFrame:frame display:YES];
}
