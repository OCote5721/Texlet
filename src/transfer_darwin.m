#import <Cocoa/Cocoa.h>

// The file representation is a package. The pasteboard representation is
// flat RTFD. Only serialize our own PDF, never decode an incoming archive.
static NSAttributedString *attachment(NSData *pdf) {
    NSFileWrapper *file = [[[NSFileWrapper alloc] initRegularFileWithContents:pdf] autorelease];
    file.preferredFilename = @"TeXlet.pdf";
    NSTextAttachment *item = [[[NSTextAttachment alloc] initWithFileWrapper:file] autorelease];
    return [NSAttributedString attributedStringWithAttachment:item];
}
static NSData *flatRTFD(NSData *pdf) {
    NSAttributedString *text = attachment(pdf);
    return [text RTFDFromRange:NSMakeRange(0, text.length) documentAttributes:@{}];
}

int texletCopy(const void *bytes, size_t length, const char *uti, const char *board) {
    @autoreleasepool {
        NSPasteboard *pasteboard = *board ?
            [NSPasteboard pasteboardWithName:[NSString stringWithUTF8String:board]] :
            NSPasteboard.generalPasteboard;
        NSData *data = [NSData dataWithBytes:bytes length:length];
        NSString *type = [NSString stringWithUTF8String:uti];
        if ([type isEqualToString:NSPasteboardTypeRTFD]) {
            NSData *rich = flatRTFD(data);
            if (!rich.length) return 0;
            [pasteboard clearContents];
            return [pasteboard setData:rich forType:type] && [pasteboard setData:data forType:NSPasteboardTypePDF];
        }
        [pasteboard clearContents];
        return [pasteboard setData:data forType:type];
    }
}

// Applications can take the image data directly. Finder can instead request
// a file at the destination, without leaving a temporary URL on the pasteboard.
@interface TeXletImagePromise : NSFilePromiseProvider
@property(nonatomic,copy) NSString *filename;
@end

@implementation TeXletImagePromise
- (void)dealloc {
    [_filename release];
    [super dealloc];
}
- (BOOL)isPackage { return [self.fileType isEqualToString:@"com.apple.rtfd"]; }
- (NSArray *)writableTypesForPasteboard:(NSPasteboard *)pb {
    NSArray *types = self.isPackage ? @[NSPasteboardTypeRTFD, NSPasteboardTypePDF] : @[self.fileType];
    return [types arrayByAddingObjectsFromArray:[super writableTypesForPasteboard:pb]];
}
- (NSPasteboardWritingOptions)writingOptionsForType:(NSString *)type pasteboard:(NSPasteboard *)pb {
    if (self.isPackage && ([type isEqualToString:NSPasteboardTypePDF] || [type isEqualToString:NSPasteboardTypeRTFD])) return 0;
    if ([type isEqualToString:self.fileType]) return 0;
    return [super writingOptionsForType:type pasteboard:pb];
}
- (id)pasteboardPropertyListForType:(NSString *)type {
    if (self.isPackage && [type isEqualToString:NSPasteboardTypeRTFD]) return flatRTFD(self.userInfo);
    if (self.isPackage && [type isEqualToString:NSPasteboardTypePDF]) return self.userInfo;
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
    return ((TeXletImagePromise *)provider).filename;
}
- (void)filePromiseProvider:(NSFilePromiseProvider *)provider writePromiseToURL:(NSURL *)url completionHandler:(void (^)(NSError *))complete {
    NSError *error = nil;
    if (((TeXletImagePromise *)provider).isPackage) {
        NSAttributedString *text = attachment(provider.userInfo);
        NSFileWrapper *wrapper = [text fileWrapperFromRange:NSMakeRange(0, text.length)
            documentAttributes:@{NSDocumentTypeDocumentAttribute:NSRTFDTextDocumentType} error:&error];
        if (wrapper && [[NSFileManager defaultManager] createDirectoryAtURL:url withIntermediateDirectories:NO attributes:nil error:&error]) {
            for (NSString *name in wrapper.fileWrappers) {
                if (![wrapper.fileWrappers[name].regularFileContents writeToURL:[url URLByAppendingPathComponent:name]
                        options:NSDataWritingWithoutOverwriting error:&error]) break;
            }
        }
    } else {
        [provider.userInfo writeToURL:url options:NSDataWritingWithoutOverwriting error:&error];
    }
    complete(error);
}
@end

int texletDrag(void *ptr, const void *bytes, size_t length, const char *uti, const char *filename, uintptr_t token) {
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
        NSString *type = [NSString stringWithUTF8String:uti];
        if ([type isEqualToString:NSPasteboardTypeRTFD]) type = @"com.apple.rtfd";
        NSImage *image = nil;
        if ([@[NSPasteboardTypePDF, NSPasteboardTypePNG, NSPasteboardTypeTIFF, @"public.jpeg", @"com.apple.rtfd"] containsObject:type])
            image = [[[NSImage alloc] initWithData:data] autorelease];
        if (!image) image = [NSImage imageNamed:NSImageNameMultipleDocuments];
        if (!image || image.size.width <= 0 || image.size.height <= 0) return 0;
        TeXletImagePromise *promise = [[[TeXletImagePromise alloc] initWithFileType:type delegate:source] autorelease];
        promise.userInfo = data;
        promise.filename = [NSString stringWithUTF8String:filename];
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
