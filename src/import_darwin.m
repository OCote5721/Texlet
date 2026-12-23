#import <Cocoa/Cocoa.h>

extern void texletReleaseDrop(uintptr_t);
extern void texletDropped(uintptr_t, void *, int, char *);

int texletPaste(void **bytes, int limit) {
    @autoreleasepool {
        NSData *pdf = [NSPasteboard.generalPasteboard dataForType:NSPasteboardTypePDF];
        if (pdf.length > limit) return -1;
        if (!pdf.length) return 0;
        *bytes = malloc(pdf.length);
        if (!*bytes) return -1;
        memcpy(*bytes, pdf.bytes, pdf.length);
        return (int)pdf.length;
    }
}

// Wails' macOS file-drop view handles filenames only. Accept PDF pasteboard
// data from LaTeXiT too, without intercepting editor clicks or plain text.
@interface TeXletPDFDrop : NSView <NSDraggingDestination>
@property(nonatomic) uintptr_t handle;
@property(nonatomic) int limit;
@end

@implementation TeXletPDFDrop
- (NSView *)hitTest:(NSPoint)point { return nil; }
- (NSDragOperation)draggingEntered:(id<NSDraggingInfo>)sender {
    if (sender.draggingSource) return NSDragOperationNone;
    return NSDragOperationCopy;
}
- (BOOL)prepareForDragOperation:(id<NSDraggingInfo>)sender { return !sender.draggingSource; }
- (BOOL)performDragOperation:(id<NSDraggingInfo>)sender {
    NSPasteboard *pb = sender.draggingPasteboard;
    if (sender.draggingSource) return NO;
    if (pb.pasteboardItems.count == 1) {
        NSData *pdf = [pb dataForType:NSPasteboardTypePDF];
        if (pdf.length) {
            texletDropped(self.handle, (void *)pdf.bytes, pdf.length > self.limit ? -1 : (int)pdf.length, NULL);
            return YES;
        }
        NSString *fileURL = [pb stringForType:NSPasteboardTypeFileURL];
        NSURL *url = fileURL ? [NSURL URLWithString:fileURL] : nil;
        if (url.isFileURL && (!url.host.length || [url.host isEqualToString:@"localhost"])) {
            texletDropped(self.handle, NULL, 0, (char *)url.fileSystemRepresentation);
            return YES;
        }
    }
    texletDropped(self.handle, NULL, 0, NULL);
    return NO;
}
- (void)dealloc {
    texletReleaseDrop(_handle);
    [super dealloc];
}
@end

void texletRegisterDrop(void *ptr, uintptr_t handle, int limit) {
    NSView *content = [(NSWindow *)ptr contentView];
    TeXletPDFDrop *view = [[TeXletPDFDrop alloc] initWithFrame:content.bounds];
    view.handle = handle;
    view.limit = limit;
    view.autoresizingMask = NSViewWidthSizable | NSViewHeightSizable;
    [view registerForDraggedTypes:@[NSPasteboardTypePDF, NSPasteboardTypeFileURL]];
    [content addSubview:view positioned:NSWindowAbove relativeTo:nil];
    [view release];
}
