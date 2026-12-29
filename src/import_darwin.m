#import <Cocoa/Cocoa.h>
#import <UniformTypeIdentifiers/UniformTypeIdentifiers.h>

extern void texletReleaseDrop(uintptr_t);
extern void texletDropped(uintptr_t, void *, int, char *, int);

static NSData *formulaData(NSPasteboard *pb) {
    for (NSString *type in @[NSPasteboardTypePDF, @"public.svg-image", @"com.adobe.encapsulated-postscript",
                             NSPasteboardTypePNG, @"public.jpeg", NSPasteboardTypeTIFF, NSPasteboardTypeHTML]) {
        if ([pb.types containsObject:type]) return [pb dataForType:type];
    }
    return nil;
}

int texletPaste(void **bytes, int limit, int *kind) {
    @autoreleasepool {
        NSPasteboard *pb = NSPasteboard.generalPasteboard;
        NSData *data = formulaData(pb);
        if (data && [pb.types containsObject:NSPasteboardTypePDF] && [pb.types containsObject:NSPasteboardTypeRTFD]) *kind = 2;
        if (!data) {
            data = [pb dataForType:NSPasteboardTypeString];
            *kind = 1;
        }
        if (data.length > limit) return -1;
        if (!data.length) return 0;
        *bytes = malloc(data.length);
        if (!*bytes) return -1;
        memcpy(*bytes, data.bytes, data.length);
        return (int)data.length;
    }
}

// Wails' macOS file-drop view handles filenames only. Accept image pasteboard
// data from LaTeXiT too, without intercepting editor clicks or plain text.
@interface TeXletFormulaDrop : NSView <NSDraggingDestination>
@property(nonatomic) uintptr_t handle;
@property(nonatomic) int limit;
@end

@implementation TeXletFormulaDrop
- (NSView *)hitTest:(NSPoint)point { return nil; }
- (NSDragOperation)draggingEntered:(id<NSDraggingInfo>)sender {
    if (sender.draggingSource) return NSDragOperationNone;
    // Don't claim ordinary rich text dragged into the source editor.
    NSPasteboard *pb = sender.draggingPasteboard;
    if ([pb.types containsObject:NSPasteboardTypeHTML] && ![pb.types containsObject:NSPasteboardTypeFileURL]) {
        NSData *html = [pb dataForType:NSPasteboardTypeHTML];
        NSData *marker = [@"<!--latexit:" dataUsingEncoding:NSUTF8StringEncoding];
        if (html.length > self.limit || [html rangeOfData:marker options:0 range:NSMakeRange(0, html.length)].location == NSNotFound)
            return NSDragOperationNone;
    }
    return NSDragOperationCopy;
}
- (BOOL)prepareForDragOperation:(id<NSDraggingInfo>)sender { return !sender.draggingSource; }
- (BOOL)performDragOperation:(id<NSDraggingInfo>)sender {
    NSPasteboard *pb = sender.draggingPasteboard;
    if (sender.draggingSource) return NO;
    if (pb.pasteboardItems.count == 1) {
        NSData *data = formulaData(pb);
        if (data.length) {
            texletDropped(self.handle, (void *)data.bytes, data.length > self.limit ? -1 : (int)data.length, NULL, [pb.types containsObject:NSPasteboardTypePDF] && [pb.types containsObject:NSPasteboardTypeRTFD]);
            return YES;
        }
        NSString *fileURL = [pb stringForType:NSPasteboardTypeFileURL];
        NSURL *url = fileURL ? [NSURL URLWithString:fileURL] : nil;
        if (url.isFileURL && (!url.host.length || [url.host isEqualToString:@"localhost"])) {
            texletDropped(self.handle, NULL, 0, (char *)url.fileSystemRepresentation, 0);
            return YES;
        }
    }
    texletDropped(self.handle, NULL, 0, NULL, 0);
    return NO;
}
- (void)dealloc {
    texletReleaseDrop(_handle);
    [super dealloc];
}
@end

void texletRegisterDrop(void *ptr, uintptr_t handle, int limit) {
    NSView *content = [(NSWindow *)ptr contentView];
    TeXletFormulaDrop *view = [[TeXletFormulaDrop alloc] initWithFrame:content.bounds];
    view.handle = handle;
    view.limit = limit;
    view.autoresizingMask = NSViewWidthSizable | NSViewHeightSizable;
    [view registerForDraggedTypes:@[NSPasteboardTypePDF, NSPasteboardTypePNG, @"public.jpeg", NSPasteboardTypeTIFF, @"public.svg-image", @"com.adobe.encapsulated-postscript", NSPasteboardTypeHTML, NSPasteboardTypeFileURL]];
    [content addSubview:view positioned:NSWindowAbove relativeTo:nil];
    [view release];
}

extern void texletFormulaChosen(uintptr_t token, char *path);

void texletOpenFormula(void *window, const char *extensions, uintptr_t token) {
    NSOpenPanel *panel = [NSOpenPanel openPanel];
    panel.title = @"打开公式";
    panel.message = @"恢复到当前窗口，可撤销，不自动编译";
    panel.canChooseFiles = YES;
    panel.canChooseDirectories = NO;
    panel.treatsFilePackagesAsDirectories = NO;
    panel.allowsMultipleSelection = NO;
    NSMutableOrderedSet<UTType *> *types = [NSMutableOrderedSet orderedSet];
    for (NSString *ext in [[NSString stringWithUTF8String:extensions] componentsSeparatedByString:@";"]) {
        // Include package types as well as regular files.
        [types addObjectsFromArray:[UTType typesWithTag:ext tagClass:UTTagClassFilenameExtension conformingToType:nil]];
    }
    panel.allowedContentTypes = types.array;
    [panel beginSheetModalForWindow:(NSWindow *)window completionHandler:^(NSModalResponse response) {
        NSURL *url = response == NSModalResponseOK ? panel.URL : nil;
        texletFormulaChosen(token, url.isFileURL ? (char *)url.fileSystemRepresentation : NULL);
    }];
}
