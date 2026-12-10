// Renders an SVG to a square PNG with a transparent background, with the
// AppKit that comes with macOS. It is a tool of scripts/package-macos-app.sh,
// not code of the application: nothing here is part of the product.
//
// Usage: swift scripts/render-icon.swift <icon.svg> <icon.png> <size-in-pixels>
// Decisions: specs/036-macos-support/research.md (R10).
import AppKit

let arguments = CommandLine.arguments
guard arguments.count == 4, let size = Int(arguments[3]), size > 0,
      let image = NSImage(contentsOfFile: arguments[1]) else {
    FileHandle.standardError.write("usage: render-icon.swift <icon.svg> <icon.png> <size>\n".data(using: .utf8)!)
    exit(1)
}
guard let bitmap = NSBitmapImageRep(
    bitmapDataPlanes: nil, pixelsWide: size, pixelsHigh: size, bitsPerSample: 8, samplesPerPixel: 4,
    hasAlpha: true, isPlanar: false, colorSpaceName: .deviceRGB, bytesPerRow: 0, bitsPerPixel: 0) else {
    FileHandle.standardError.write("render-icon: cannot create the bitmap\n".data(using: .utf8)!)
    exit(1)
}
NSGraphicsContext.saveGraphicsState()
NSGraphicsContext.current = NSGraphicsContext(bitmapImageRep: bitmap)
image.draw(in: NSRect(x: 0, y: 0, width: size, height: size))
NSGraphicsContext.restoreGraphicsState()
guard let png = bitmap.representation(using: .png, properties: [:]) else {
    FileHandle.standardError.write("render-icon: cannot encode the PNG\n".data(using: .utf8)!)
    exit(1)
}
try png.write(to: URL(fileURLWithPath: arguments[2]))
