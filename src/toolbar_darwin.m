#import <Cocoa/Cocoa.h>

void applyTeXletTheme(void *ptr, int theme) {
    NSWindow *window = (NSWindow *)ptr;
    window.appearance = theme ? [NSAppearance appearanceNamed:
        theme == 2 ? NSAppearanceNameDarkAqua : NSAppearanceNameAqua] : nil;
}

// Wails creates an AppKit content rect but reports the outer frame on resize.
void restoreTeXletFrame(void *ptr, int width, int height) {
    NSWindow *window = (NSWindow *)ptr;
    if (!window) return;
    NSRect work = (window.screen ?: NSScreen.mainScreen).visibleFrame;
    NSRect frame = NSMakeRect(0, 0, MIN(width, work.size.width), MIN(height, work.size.height));
    frame.origin.x = round(NSMidX(work) - frame.size.width / 2);
    frame.origin.y = round(NSMidY(work) - frame.size.height / 2);
    [window setFrame:frame display:YES];
}
