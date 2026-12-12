import { useEffect, useRef, useState } from "react";
import { RotateCcw, RotateCw, ZoomIn, ZoomOut } from "lucide-react";

type PreviewZoomableImageProps = {
  src: string;
  alt: string;
};

const MIN_SCALE = 1;
const MAX_SCALE = 4;
const SCALE_STEP = 0.5;

// Renders a result sheet image with zoom, 90-degree rotation, drag-to-pan, and reset controls.
export function PreviewZoomableImage({ src, alt }: PreviewZoomableImageProps) {
  const [scale, setScale] = useState(1);
  const [rotation, setRotation] = useState(0);
  const [offset, setOffset] = useState({ x: 0, y: 0 });
  const [isDragging, setIsDragging] = useState(false);
  const containerRef = useRef<HTMLDivElement>(null);
  const dragStartRef = useRef({ x: 0, y: 0 });

  // Reset zoom, rotation, and pan whenever the image source changes
  useEffect(() => {
    setScale(1);
    setRotation(0);
    setOffset({ x: 0, y: 0 });
  }, [src]);

  const handleZoomIn = () => setScale((s) => Math.min(MAX_SCALE, +(s + SCALE_STEP).toFixed(2)));
  const handleZoomOut = () => {
    setScale((s) => {
      const next = Math.max(MIN_SCALE, +(s - SCALE_STEP).toFixed(2));
      if (next === 1) setOffset({ x: 0, y: 0 });
      return next;
    });
  };
  const handleRotate = () => setRotation((r) => (r + 90) % 360);
  const handleReset = () => {
    setScale(1);
    setRotation(0);
    setOffset({ x: 0, y: 0 });
  };

  // Attach a non-passive wheel listener so e.preventDefault() actually blocks parent dialog scrolling
  useEffect(() => {
    const el = containerRef.current;
    if (!el) return;

    const onWheel = (e: WheelEvent) => {
      e.preventDefault();
      e.stopPropagation();
      const delta = e.deltaY < 0 ? 0.25 : -0.25;
      setScale((s) => {
        const next = Math.min(MAX_SCALE, Math.max(MIN_SCALE, +(s + delta).toFixed(2)));
        if (next === 1) setOffset({ x: 0, y: 0 });
        return next;
      });
    };

    el.addEventListener("wheel", onWheel, { passive: false });
    return () => el.removeEventListener("wheel", onWheel);
  }, []);

  const handlePointerDown = (e: React.PointerEvent<HTMLDivElement>) => {
    if (scale <= 1) return;
    e.currentTarget.setPointerCapture(e.pointerId);
    setIsDragging(true);
    dragStartRef.current = { x: e.clientX - offset.x, y: e.clientY - offset.y };
  };

  const handlePointerMove = (e: React.PointerEvent<HTMLDivElement>) => {
    if (!isDragging) return;
    setOffset({
      x: e.clientX - dragStartRef.current.x,
      y: e.clientY - dragStartRef.current.y,
    });
  };

  const handlePointerUp = (e: React.PointerEvent<HTMLDivElement>) => {
    if (!isDragging) return;
    e.currentTarget.releasePointerCapture(e.pointerId);
    setIsDragging(false);
  };

  const isModified = scale !== 1 || rotation !== 0;

  return (
    <div
      ref={containerRef}
      onPointerDown={handlePointerDown}
      onPointerMove={handlePointerMove}
      onPointerUp={handlePointerUp}
      onPointerCancel={handlePointerUp}
      className={`relative w-full h-full flex items-center justify-center overflow-hidden overscroll-contain select-none ${
        scale > 1 ? (isDragging ? "cursor-grabbing" : "cursor-grab") : ""
      }`}
    >
      {/* Floating zoom & rotate toolbar */}
      <div
        onPointerDown={(e) => e.stopPropagation()}
        className="absolute top-3 right-3 z-10 flex items-center gap-1 rounded-full border border-white/20 bg-black/75 px-2 py-1 text-white shadow-md backdrop-blur-sm"
      >
        <button
          type="button"
          onClick={handleZoomOut}
          disabled={scale <= MIN_SCALE}
          title="Zoom out"
          className="p-1 rounded-full hover:bg-white/15 disabled:opacity-40 disabled:cursor-not-allowed cursor-pointer transition-colors"
        >
          <ZoomOut className="size-3.5" />
        </button>
        <span className="min-w-9 text-center text-[10px] font-semibold tabular-nums">
          {Math.round(scale * 100)}%
        </span>
        <button
          type="button"
          onClick={handleZoomIn}
          disabled={scale >= MAX_SCALE}
          title="Zoom in"
          className="p-1 rounded-full hover:bg-white/15 disabled:opacity-40 disabled:cursor-not-allowed cursor-pointer transition-colors"
        >
          <ZoomIn className="size-3.5" />
        </button>
        <span className="h-3.5 w-px bg-white/20 mx-0.5" />
        <button
          type="button"
          onClick={handleRotate}
          title="Rotate 90°"
          className="p-1 rounded-full hover:bg-white/15 cursor-pointer transition-colors"
        >
          <RotateCw className="size-3.5" />
        </button>
        {isModified && (
          <button
            type="button"
            onClick={handleReset}
            title="Reset view"
            className="p-1 rounded-full hover:bg-white/15 cursor-pointer transition-colors"
          >
            <RotateCcw className="size-3.5" />
          </button>
        )}
      </div>

      <img
        src={src}
        alt={alt}
        draggable={false}
        style={{
          transform: `translate(${offset.x}px, ${offset.y}px) scale(${scale}) rotate(${rotation}deg)`,
        }}
        className={`max-h-[78vh] w-full object-contain ${
          isDragging ? "" : "transition-transform duration-150 ease-out"
        }`}
      />
    </div>
  );
}
