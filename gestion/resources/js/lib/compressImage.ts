// compressImage shrinks a photo in the browser before it is sent: at most 2048 px on its longer
// side, re-encoded as JPEG, upright as the camera meant it (the EXIF orientation is applied, and
// the EXIF data, GPS position included, is left behind). A photo already small enough is sent as
// it is, and one the browser cannot read (HEIC outside Safari) too: the server then explains.
const MAX_SIDE = 2048;
const QUALITY = 0.82;
const SMALL_ENOUGH = 700 * 1024;
const SENDABLE = ['image/jpeg', 'image/png', 'image/webp'];

export async function compressImage(file: File): Promise<File> {
    let bitmap: ImageBitmap;
    try {
        bitmap = await createImageBitmap(file, { imageOrientation: 'from-image' });
    } catch {
        return file;
    }
    const scale = Math.min(1, MAX_SIDE / Math.max(bitmap.width, bitmap.height));
    const sendable = SENDABLE.includes(file.type);
    if (scale === 1 && sendable && file.size <= SMALL_ENOUGH) {
        bitmap.close();
        return file;
    }
    const width = Math.round(bitmap.width * scale);
    const height = Math.round(bitmap.height * scale);
    const blob = await encode(bitmap, width, height).finally(() => bitmap.close());
    if (!blob || (sendable && blob.size >= file.size)) return file;
    const name = file.name.replace(/\.[^.]*$/, '') + '.jpg';
    return new File([blob], name, { type: 'image/jpeg', lastModified: file.lastModified });
}

async function encode(bitmap: ImageBitmap, width: number, height: number): Promise<Blob | null> {
    if (typeof OffscreenCanvas !== 'undefined') {
        const canvas = new OffscreenCanvas(width, height);
        const ctx = canvas.getContext('2d');
        if (!ctx) return null;
        paint(ctx, bitmap, width, height);
        return canvas.convertToBlob({ type: 'image/jpeg', quality: QUALITY });
    }
    const canvas = document.createElement('canvas');
    canvas.width = width;
    canvas.height = height;
    const ctx = canvas.getContext('2d');
    if (!ctx) return null;
    paint(ctx, bitmap, width, height);
    return new Promise((resolve) => canvas.toBlob(resolve, 'image/jpeg', QUALITY));
}

// A transparent PNG gets a white background rather than JPEG's black.
function paint(
    ctx: CanvasRenderingContext2D | OffscreenCanvasRenderingContext2D,
    bitmap: ImageBitmap,
    width: number,
    height: number,
) {
    ctx.fillStyle = '#ffffff';
    ctx.fillRect(0, 0, width, height);
    ctx.drawImage(bitmap, 0, 0, width, height);
}
