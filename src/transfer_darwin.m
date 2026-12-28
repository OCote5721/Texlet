#import <Cocoa/Cocoa.h>

int texletCopy(const void *bytes, size_t length, const char *uti, const char *board) {
    @autoreleasepool {
        NSPasteboard *pasteboard = *board ?
            [NSPasteboard pasteboardWithName:[NSString stringWithUTF8String:board]] :
            NSPasteboard.generalPasteboard;
        NSData *data = [NSData dataWithBytes:bytes length:length];
        [pasteboard clearContents];
        return [pasteboard setData:data forType:[NSString stringWithUTF8String:uti]];
    }
}

// Applications can take the image data directly. Finder can instead request
// a file at the destination, without leaving a temporary URL on the pasteboard.
@interface TeXletImagePromise : NSFilePromiseProvider
@end

@implementation TeXletImagePromise
- (NSArray *)writableTypesForPasteboard:(NSPasteboard *)pb {
    return [@[self.fileType] arrayByAddingObjectsFromArray:[super writableTypesForPasteboard:pb]];
}
- (NSPasteboardWritingOptions)writingOptionsForType:(NSString *)type pasteboard:(NSPasteboard *)pb {
    if ([type isEqualToString:self.fileType]) return 0;
    return [super writingOptionsForType:type pasteboard:pb];
}
- (id)pasteboardPropertyListForType:(NSString *)type {
    if ([type isEqualToString:self.fileType]) return self.userInfo;
    return [super pasteboardPropertyListForType:type];
}
@end

extern void texletDragEnded(uintptr_t token, int success);

@interface TeXletImageSource : NSObject <NSDraggingSource,NSFilePromiseProviderDelegate>
@property (nonatomic, retain) NSMutableDictionary *sessions;
@end

@implementation TeXletImageSource
- (void)draggingSession:(NSDraggingSession *)session endedAtPoint:(NSPoint)point operation:(NSDragOperation)operation {
    NSNumber *key = @(session.draggingSequenceNumber);
    uintptr_t token = [self.sessions[key] unsignedLongLongValue];
    [self.sessions removeObjectForKey:key];
    if (token) texletDragEnded(token, operation != NSDragOperationNone);
}
- (NSDragOperation)draggingSession:(NSDraggingSession *)session sourceOperationMaskForDraggingContext:(NSDraggingContext)context {
    return NSDragOperationCopy;
}
- (NSString *)filePromiseProvider:(NSFilePromiseProvider *)provider fileNameForType:(NSString *)type {
    if ([type isEqualToString:@"public.jpeg"]) return @"TeXlet.jpg";
    if ([type isEqualToString:NSPasteboardTypeTIFF]) return @"TeXlet.tiff";
    return [type isEqualToString:NSPasteboardTypePNG] ? @"TeXlet.png" : @"TeXlet.pdf";
}
- (void)filePromiseProvider:(NSFilePromiseProvider *)provider writePromiseToURL:(NSURL *)url completionHandler:(void (^)(NSError *))complete {
    NSError *error = nil;
    [provider.userInfo writeToURL:url options:NSDataWritingWithoutOverwriting error:&error];
    complete(error);
}
@end

int texletDrag(void *ptr, const void *bytes, size_t length, const char *uti, uintptr_t token) {
    @autoreleasepool {
        NSWindow *window = (NSWindow *)ptr;
        NSView *view = window.contentView;
        if (!view || !window.visible || !(NSEvent.pressedMouseButtons & 1)) return 0;
        // The source and weak promise delegate must outlive the binding call.
        static TeXletImageSource *source;
        if (!source) {
            source = [TeXletImageSource new];
            source.sessions = [NSMutableDictionary dictionary];
        }
        NSData *data = [NSData dataWithBytes:bytes length:length];
        NSImage *image = [[[NSImage alloc] initWithData:data] autorelease];
        if (!image || image.size.width <= 0 || image.size.height <= 0) return 0;
        TeXletImagePromise *promise = [[[TeXletImagePromise alloc] initWithFileType:[NSString stringWithUTF8String:uti] delegate:source] autorelease];
        promise.userInfo = data;
        NSDraggingItem *item = [[[NSDraggingItem alloc] initWithPasteboardWriter:promise] autorelease];
        NSPoint location = window.mouseLocationOutsideOfEventStream;
        NSPoint center = [view convertPoint:location fromView:nil];
        CGFloat scale = MIN(1, MIN(320/image.size.width, 200/image.size.height));
        CGFloat w = image.size.width * scale, h = image.size.height * scale;
        [item setDraggingFrame:NSMakeRect(center.x-w/2, center.y-h/2, w, h) contents:image];
        NSEvent *event = NSApp.currentEvent;
        // The asynchronous WebView call may arrive after AppKit finished
        // dispatching the original drag event.
        if (event.window != window || event.type != NSEventTypeLeftMouseDragged) {
            event = [NSEvent mouseEventWithType:NSEventTypeLeftMouseDragged location:location
                modifierFlags:NSEvent.modifierFlags timestamp:NSProcessInfo.processInfo.systemUptime
                windowNumber:window.windowNumber context:nil eventNumber:0 clickCount:1 pressure:1];
        }
        NSDraggingSession *session = [view beginDraggingSessionWithItems:@[item] event:event source:source];
        if (!session) return 0;
        source.sessions[@(session.draggingSequenceNumber)] = @(token);
        return 1;
    }
}
