package main

/*
#cgo LDFLAGS: -framework CoreGraphics -framework ImageIO
#include <CoreGraphics/CoreGraphics.h>
#include <ImageIO/ImageIO.h>

// Draw the first page into a bounded bitmap. Do not open the imported PDF
// in a WebView, resolve actions, invoke TeX, or pass it to Ghostscript.
static CFDataRef texletPagePreview(const void *p, size_t n, int w, int h) {
    CFDataRef copy = CFDataCreate(NULL,p,n);
    if (!copy) return NULL;
    CGDataProviderRef provider = CGDataProviderCreateWithCFData(copy);
    CFRelease(copy);
    if (!provider) return NULL;
    CGPDFDocumentRef doc = CGPDFDocumentCreateWithProvider(provider);
    CGDataProviderRelease(provider);
    if (!doc) return NULL;
    CGPDFPageRef page = CGPDFDocumentGetNumberOfPages(doc)==1 && !CGPDFDocumentIsEncrypted(doc)
        ? CGPDFDocumentGetPage(doc,1) : NULL;
    // Core Graphics can center a small page at 1:1 in a larger destination.
    // Resolve crop origin and rotation in page points, then explicitly apply
    // the preview sampling scale to the entire oriented page.
    CGRect crop = page ? CGPDFPageGetBoxRect(page,kCGPDFCropBox) : CGRectZero;
    if (CGRectIsEmpty(crop) || !isfinite(crop.size.width) || !isfinite(crop.size.height)) {
        CGPDFDocumentRelease(doc);
        return NULL;
    }
    bool sideways = CGPDFPageGetRotationAngle(page) % 180 != 0;
    CGRect sheet = CGRectMake(0,0,sideways ? crop.size.height : crop.size.width,
                                   sideways ? crop.size.width : crop.size.height);
    CFMutableDataRef result = NULL;
    CGColorSpaceRef rgb = CGColorSpaceCreateWithName(kCGColorSpaceSRGB);
    CGContextRef bitmap = CGBitmapContextCreate(NULL,w,h,8,0,rgb,kCGImageAlphaPremultipliedLast);
    CGColorSpaceRelease(rgb);
    if (bitmap) {
        CGRect target = CGRectMake(0,0,w,h);
        CGContextClearRect(bitmap,target);
        CGContextScaleCTM(bitmap,w/sheet.size.width,h/sheet.size.height);
        CGContextConcatCTM(bitmap, CGPDFPageGetDrawingTransform(page,kCGPDFCropBox,sheet,0,true));
        CGContextDrawPDFPage(bitmap,page);
        CGImageRef img = CGBitmapContextCreateImage(bitmap);
        if (img) {
            result = CFDataCreateMutable(NULL,0);
            CGImageDestinationRef dest = CGImageDestinationCreateWithData(result,CFSTR("public.png"),1,NULL);
            if (dest) CGImageDestinationAddImage(dest,img,NULL);
            if (!dest || !CGImageDestinationFinalize(dest)) {
                CFRelease(result);
                result = NULL;
            }
            if (dest) CFRelease(dest);
            CGImageRelease(img);
        }
        CGContextRelease(bitmap);
    }
    CGPDFDocumentRelease(doc);
    return result;
}
*/
import "C"

import (
	"context"
	"unsafe"
)

func renderImportedPDF(ctx context.Context, data []byte, width, height int) []byte {
	if ctx.Err() != nil || len(data) == 0 {
		return nil
	}
	png := C.texletPagePreview(unsafe.Pointer(&data[0]), C.size_t(len(data)), C.int(width), C.int(height))
	if png == 0 {
		return nil
	}
	defer C.CFRelease(C.CFTypeRef(png))
	n := C.CFDataGetLength(png)
	if n <= 0 || n > 20<<20 {
		return nil
	}
	return C.GoBytes(unsafe.Pointer(C.CFDataGetBytePtr(png)), C.int(n))
}
