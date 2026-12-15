'use client';

import { ChangeEvent, PointerEvent, useEffect, useRef, useState } from 'react';

type Point = { x: number; y: number };
type Stroke = { points: Point[]; width: number };

const MAX_FILE_BYTES = 15 * 1024 * 1024;
const MAX_PIXELS = 8_000_000;

function paintMask(context: CanvasRenderingContext2D, strokes: Stroke[]) {
  context.clearRect(0, 0, context.canvas.width, context.canvas.height);
  context.fillStyle = '#fff';
  context.strokeStyle = '#fff';
  context.lineCap = 'round';
  context.lineJoin = 'round';
  for (const stroke of strokes) {
    if (stroke.points.length === 0) continue;
    context.lineWidth = stroke.width;
    context.beginPath();
    context.moveTo(stroke.points[0].x, stroke.points[0].y);
    for (const point of stroke.points.slice(1)) context.lineTo(point.x, point.y);
    if (stroke.points.length === 1) {
      context.arc(stroke.points[0].x, stroke.points[0].y, stroke.width / 2, 0, Math.PI * 2);
      context.fill();
    } else {
      context.stroke();
    }
  }
}

function createRedactedCanvas(bitmap: ImageBitmap, strokes: Stroke[]): HTMLCanvasElement {
  const output = document.createElement('canvas');
  output.width = bitmap.width;
  output.height = bitmap.height;
  const outputContext = output.getContext('2d');
  if (!outputContext) throw new Error('Browser tidak dapat memproses gambar ini.');

  const mask = document.createElement('canvas');
  mask.width = bitmap.width;
  mask.height = bitmap.height;
  const maskContext = mask.getContext('2d');
  if (!maskContext) throw new Error('Browser tidak dapat membuat area sensor.');
  paintMask(maskContext, strokes);

  const blurred = document.createElement('canvas');
  blurred.width = bitmap.width;
  blurred.height = bitmap.height;
  const blurredContext = blurred.getContext('2d');
  if (!blurredContext) throw new Error('Browser tidak dapat membuat lapisan blur.');
  const radius = Math.max(24, Math.round(Math.min(bitmap.width, bitmap.height) * 0.035));
  blurredContext.filter = `blur(${radius}px)`;
  blurredContext.drawImage(bitmap, 0, 0);
  blurredContext.filter = 'none';
  blurredContext.globalCompositeOperation = 'destination-in';
  blurredContext.drawImage(mask, 0, 0);

  outputContext.drawImage(bitmap, 0, 0);
  outputContext.drawImage(blurred, 0, 0);
  return output;
}

export default function EvidenceCanvas({ onRedacted }: { onRedacted?: (file: File | null) => void }) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const [sourceFile, setSourceFile] = useState<File | null>(null);
  const [bitmap, setBitmap] = useState<ImageBitmap | null>(null);
  const [strokes, setStrokes] = useState<Stroke[]>([]);
  const [drawing, setDrawing] = useState(false);
  const [brushSize, setBrushSize] = useState(64);
  const [error, setError] = useState('');
  const [message, setMessage] = useState('');
  const [downloadUrl, setDownloadUrl] = useState('');
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (!sourceFile) {
      setBitmap(null);
      setStrokes([]);
      return;
    }
    let cancelled = false;
    let loaded: ImageBitmap | null = null;
    setBitmap(null);
    setStrokes([]);
    setError('');
    setMessage('');
    createImageBitmap(sourceFile, { imageOrientation: 'from-image' }).then((nextBitmap) => {
      loaded = nextBitmap;
      if (cancelled) { nextBitmap.close(); return; }
      if (nextBitmap.width * nextBitmap.height > MAX_PIXELS) {
        nextBitmap.close();
        setError('Resolusi gambar terlalu besar untuk diproses dengan aman di perangkat ini.');
        return;
      }
      setStrokes([]);
      setBitmap(nextBitmap);
    }).catch(() => setError('Gambar tidak dapat dibuka. Pilih file PNG, JPG, atau WebP.'));
    return () => { cancelled = true; loaded?.close(); };
  }, [sourceFile]);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas || !bitmap) return;
    canvas.width = bitmap.width;
    canvas.height = bitmap.height;
    const context = canvas.getContext('2d');
    if (!context) return;
    const output = createRedactedCanvas(bitmap, strokes);
    context.drawImage(output, 0, 0);

    if (strokes.length > 0) {
      const mask = document.createElement('canvas');
      mask.width = bitmap.width;
      mask.height = bitmap.height;
      const maskContext = mask.getContext('2d');
      if (maskContext) {
        paintMask(maskContext, strokes);
        const overlay = document.createElement('canvas');
        overlay.width = bitmap.width;
        overlay.height = bitmap.height;
        const overlayContext = overlay.getContext('2d');
        if (overlayContext) {
          overlayContext.fillStyle = 'rgba(174, 48, 42, 0.25)';
          overlayContext.fillRect(0, 0, overlay.width, overlay.height);
          overlayContext.globalCompositeOperation = 'destination-in';
          overlayContext.drawImage(mask, 0, 0);
          context.drawImage(overlay, 0, 0);
        }
      }
    }
  }, [bitmap, strokes]);

  useEffect(() => () => { if (downloadUrl) URL.revokeObjectURL(downloadUrl); }, [downloadUrl]);

  function handleFileChange(event: ChangeEvent<HTMLInputElement>) {
    const file = event.target.files?.[0];
    event.target.value = '';
    if (!file) return;
    onRedacted?.(null);
    if (!['image/png', 'image/jpeg', 'image/webp'].includes(file.type)) {
      setSourceFile(null);
      setError('Pilih gambar PNG, JPG, atau WebP.');
      return;
    }
    if (file.size > MAX_FILE_BYTES) {
      setSourceFile(null);
      setError('Ukuran file maksimal 15 MB.');
      return;
    }
    if (downloadUrl) URL.revokeObjectURL(downloadUrl);
    setDownloadUrl('');
    setSourceFile(file);
    setError('');
    setMessage('');
  }

  function getPoint(event: PointerEvent<HTMLCanvasElement>): Point {
    const rect = event.currentTarget.getBoundingClientRect();
    return {
      x: Math.max(0, Math.min(bitmap!.width, (event.clientX - rect.left) * bitmap!.width / rect.width)),
      y: Math.max(0, Math.min(bitmap!.height, (event.clientY - rect.top) * bitmap!.height / rect.height)),
    };
  }

  function startStroke(event: PointerEvent<HTMLCanvasElement>) {
    if (!bitmap) return;
    event.preventDefault();
    onRedacted?.(null);
    event.currentTarget.setPointerCapture(event.pointerId);
    setDrawing(true);
    setMessage('');
    setStrokes((current) => [...current, { points: [getPoint(event)], width: brushSize }]);
  }

  function continueStroke(event: PointerEvent<HTMLCanvasElement>) {
    if (!drawing) return;
    event.preventDefault();
    const point = getPoint(event);
    setStrokes((current) => {
      if (current.length === 0) return current;
      const next = current.slice();
      const last = next[next.length - 1];
      next[next.length - 1] = { ...last, points: [...last.points, point] };
      return next;
    });
  }

  function endStroke(event: PointerEvent<HTMLCanvasElement>) {
    if (!drawing) return;
    setDrawing(false);
    if (event.currentTarget.hasPointerCapture(event.pointerId)) event.currentTarget.releasePointerCapture(event.pointerId);
  }

  function exportRedacted() {
    if (!bitmap || strokes.length === 0) {
      setError('Tandai dulu bagian yang berisi nama atau nomor pribadi.');
      return;
    }
    setLoading(true);
    setError('');
    createRedactedCanvas(bitmap, strokes).toBlob((blob) => {
      setLoading(false);
      if (!blob) {
        setError('Gambar tersensor tidak dapat dibuat. Coba lagi.');
        return;
      }
      if (downloadUrl) URL.revokeObjectURL(downloadUrl);
      const file = new File([blob], `${sourceFile?.name.replace(/\.[^.]+$/, '') || 'bukti'}-tersensor.png`, { type: 'image/png' });
      const url = URL.createObjectURL(blob);
      setDownloadUrl(url);
      setMessage('Salinan tersensor siap. File asli tetap di perangkat Anda.');
      onRedacted?.(file);
    }, 'image/png');
  }

  return (
    <section className="evidence-tool" aria-labelledby="evidence-title">
      <div className="evidence-heading">
        <div>
          <p className="eyebrow">PRIVASI BUKTI</p>
          <h2 id="evidence-title">Sensor informasi pribadi</h2>
          <p>Usap di atas nama, nomor rekening, alamat, atau detail lain yang tidak perlu dibagikan.</p>
        </div>
        <span className="local-badge"><span aria-hidden="true">●</span> Diproses di perangkat</span>
      </div>

      <label className="evidence-file-button">
        <input type="file" accept="image/png,image/jpeg,image/webp" onChange={handleFileChange} />
        {sourceFile ? 'Pilih gambar lain' : 'Pilih bukti gambar'}
      </label>
      <p className="evidence-note">PNG, JPG, atau WebP · maksimal 15 MB. File asli tidak dikirim ke server.</p>

      {bitmap && <>
        <div className="brush-controls">
          <label htmlFor="brush-size">Ukuran kuas <strong>{brushSize}px</strong></label>
          <input id="brush-size" type="range" min="24" max="160" step="4" value={brushSize} onChange={(event) => setBrushSize(Number(event.target.value))} />
          <button type="button" className="tool-secondary" onClick={() => { onRedacted?.(null); setStrokes((current) => current.slice(0, -1)); }} disabled={strokes.length === 0}>Urungkan</button>
          <button type="button" className="tool-secondary" onClick={() => { onRedacted?.(null); setStrokes([]); }} disabled={strokes.length === 0}>Bersihkan</button>
        </div>
        <div className="canvas-frame">
          <canvas
            ref={canvasRef}
            className="evidence-canvas"
            aria-label="Pratinjau bukti. Usap untuk menandai bagian yang ingin diburamkan."
            onPointerDown={startStroke}
            onPointerMove={continueStroke}
            onPointerUp={endStroke}
            onPointerCancel={endStroke}
          />
        </div>
        <div className="evidence-actions">
          <button className="tool-primary" type="button" onClick={exportRedacted} disabled={loading || strokes.length === 0}>
            {loading ? 'Membuat salinan…' : 'Buat salinan tersensor'}
          </button>
          {downloadUrl && <a className="tool-secondary download-link" href={downloadUrl} download={`${sourceFile?.name.replace(/\.[^.]+$/, '') || 'bukti'}-tersensor.png`}>Unduh PNG</a>}
        </div>
      </>}
      {error && <p className="error-message" role="alert">{error}</p>}
      {message && <p className="evidence-success" role="status">{message}</p>}
      <p className="evidence-privacy">Periksa hasil unduhan sebelum dibagikan. Area yang tidak Anda tandai tidak akan diburamkan.</p>
    </section>
  );
}
