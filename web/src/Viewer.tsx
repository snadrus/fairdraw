import { useEffect, useRef, useState } from "react";
import * as pdfjs from "pdfjs-dist";
import workerUrl from "pdfjs-dist/build/pdf.worker.min.mjs?url";
import type { PDFPageProxy } from "pdfjs-dist";
import type { Form3Row, Session, TextBox } from "./types";

pdfjs.GlobalWorkerOptions.workerSrc = workerUrl;

type Props = {
  session: Session;
  selected: number | null;
  tool: "pan" | "add";
  onSelect: (charNo: number) => void;
  onMove: (charNo: number, x: number, y: number) => void;
  onAdd: (x: number, y: number) => void;
  onTexts: (items: TextBox[]) => void;
  onError: (message: string) => void;
};

type Drag = { charNo: number; x: number; y: number };

export function Viewer({ session, selected, tool, onSelect, onMove, onAdd, onTexts, onError }: Props) {
  const scrollRef = useRef<HTMLDivElement>(null);
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const svgRef = useRef<SVGSVGElement>(null);
  const pageRef = useRef<PDFPageProxy | null>(null);
  const [zoom, setZoom] = useState(80);
  const [raster, setRaster] = useState<string | null>(null);
  const [drag, setDrag] = useState<Drag | null>(null);
  const [pageReady, setPageReady] = useState(0);
  const textsSent = useRef<string>("");

  useEffect(() => {
    const pane = scrollRef.current;
    if (!pane) return;
    setZoom(openingZoom(pane, session.pageWidth, session.pageHeight));
  }, [session.id, session.pageWidth, session.pageHeight]);

  useEffect(() => {
    const el = scrollRef.current;
    if (!el) return;
    const onWheel = (e: WheelEvent) => {
      if (!e.ctrlKey && !e.metaKey) return;
      e.preventDefault();
      setZoom((z) => Math.max(36, Math.min(220, z * (e.deltaY < 0 ? 1.08 : 0.92))));
    };
    el.addEventListener("wheel", onWheel, { passive: false });
    return () => el.removeEventListener("wheel", onWheel);
  }, []);

  useEffect(() => {
    let cancel = false;
    let objectUrl: string | null = null;
    pageRef.current = null;
    setRaster(null);
    textsSent.current = "";
    const run = async () => {
      const res = await fetch(`/api/sessions/${session.id}/drawing`);
      if (!res.ok) throw new Error("drawing failed to load");
      if (session.mediaType === "application/pdf") {
        const data = new Uint8Array(await res.arrayBuffer());
        const pdf = await pdfjs.getDocument({ data, standardFontDataUrl: "/standard_fonts/" }).promise;
        const page = await pdf.getPage(1);
        if (cancel) return;
        pageRef.current = page;
        setPageReady((n) => n + 1);
        if (session.form3.length === 0) {
          const items = await extractText(page);
          if (!cancel && items.length > 0 && textsSent.current !== session.id) {
            textsSent.current = session.id;
            onTexts(items);
          }
        }
        return;
      }
      const blob = await res.blob();
      if (cancel) return;
      objectUrl = URL.createObjectURL(blob);
      setRaster(objectUrl);
    };
    run().catch((err: unknown) => {
      if (!cancel) onError(err instanceof Error ? err.message : "Could not render the drawing");
    });
    return () => {
      cancel = true;
      if (objectUrl) URL.revokeObjectURL(objectUrl);
    };
  }, [session.id, session.mediaType]);

  useEffect(() => {
    const page = pageRef.current;
    const canvas = canvasRef.current;
    if (!page || !canvas || session.mediaType !== "application/pdf") return;
    const viewport = page.getViewport({ scale: zoom / 72 });
    const ctx = canvas.getContext("2d");
    if (!ctx) return;
    canvas.width = Math.floor(viewport.width);
    canvas.height = Math.floor(viewport.height);
    const task = page.render({ canvasContext: ctx, viewport });
    task.promise.catch(() => undefined);
    return () => {
      task.cancel();
    };
  }, [zoom, pageReady, session.mediaType, session.id]);

  const width = session.pageWidth * zoom;
  const height = session.pageHeight * zoom;

  function pagePoint(e: { clientX: number; clientY: number }) {
    const svg = svgRef.current;
    if (!svg) return { x: 0, y: 0 };
    const rect = svg.getBoundingClientRect();
    return {
      x: ((e.clientX - rect.left) / rect.width) * session.pageWidth,
      y: ((e.clientY - rect.top) / rect.height) * session.pageHeight,
    };
  }

  function onSheetDown(e: React.PointerEvent<SVGSVGElement>) {
    if (tool !== "add") return;
    if ((e.target as Element).closest(".balloon")) return;
    const p = pagePoint(e);
    onAdd(p.x, p.y);
  }

  function onBalloonDown(e: React.PointerEvent<SVGGElement>, row: Form3Row) {
    e.stopPropagation();
    e.preventDefault();
    const target = e.currentTarget;
    target.setPointerCapture(e.pointerId);
    const origin = { x: e.clientX, y: e.clientY, bx: row.balloonX, by: row.balloonY };
    const svg = svgRef.current;
    const rect = svg?.getBoundingClientRect();
    const move = (ev: PointerEvent) => {
      if (!rect) return;
      const dx = ((ev.clientX - origin.x) / rect.width) * session.pageWidth;
      const dy = ((ev.clientY - origin.y) / rect.height) * session.pageHeight;
      setDrag({ charNo: row.charNo, x: origin.bx + dx, y: origin.by + dy });
    };
    const up = (ev: PointerEvent) => {
      target.removeEventListener("pointermove", move);
      target.removeEventListener("pointerup", up);
      const dx = ev.clientX - origin.x;
      const dy = ev.clientY - origin.y;
      setDrag(null);
      onSelect(row.charNo);
      if (Math.hypot(dx, dy) > 3 && rect) {
        onMove(
          row.charNo,
          origin.bx + (dx / rect.width) * session.pageWidth,
          origin.by + (dy / rect.height) * session.pageHeight,
        );
      }
    };
    target.addEventListener("pointermove", move);
    target.addEventListener("pointerup", up);
  }

  return (
    <section className="viewer">
      <div className="viewer-tools">
        <button type="button" onClick={() => setZoom((z) => Math.min(220, z * 1.15))} aria-label="Zoom in">
          Zoom in
        </button>
        <button type="button" onClick={() => setZoom((z) => Math.max(36, z / 1.15))} aria-label="Zoom out">
          Zoom out
        </button>
        <button
          type="button"
          onClick={() => {
            const pane = scrollRef.current;
            if (!pane) return;
            setZoom(fitZoom(pane, session.pageWidth, session.pageHeight));
          }}
        >
          Fit
        </button>
        <span className="meta">
          {session.pageWidth.toFixed(2)} × {session.pageHeight.toFixed(2)} in · {Math.round(zoom)} px/in
          {tool === "add" ? " · click the sheet to add a balloon" : " · drag a balloon to move it"}
        </span>
      </div>
      <div className="scroll" ref={scrollRef}>
        <div className="sheet" style={{ width, height }}>
          {session.mediaType === "application/pdf" ? (
            <canvas ref={canvasRef} />
          ) : raster ? (
            <img src={raster} alt={session.fileName} />
          ) : null}
          <svg
            ref={svgRef}
            className={tool === "add" ? "overlay add" : "overlay"}
            viewBox={`0 0 ${session.pageWidth} ${session.pageHeight}`}
            onPointerDown={onSheetDown}
          >
            {session.form3.map((row) => {
              const live = drag && drag.charNo === row.charNo;
              const x = live ? drag.x : row.balloonX;
              const y = live ? drag.y : row.balloonY;
              const r = row.balloonR || 0.16;
              const cls = [
                "balloon",
                row.passFail || "pending",
                selected === row.charNo ? "selected" : "",
              ].join(" ");
              return (
                <g
                  key={row.charNo}
                  className={cls}
                  onPointerDown={(e) => onBalloonDown(e, row)}
                >
                  <line x1={x} y1={y} x2={row.anchorX} y2={row.anchorY} stroke="#1c1915" strokeWidth={0.012} />
                  <circle
                    cx={x}
                    cy={y}
                    r={r}
                    fill={row.passFail === "fail" ? "#fff5f3" : selected === row.charNo ? "#f6e4c6" : "#fffdf8"}
                    stroke={row.passFail === "fail" ? "#9d332c" : row.passFail === "pass" ? "#1c6b43" : "#7c4708"}
                    strokeWidth={selected === row.charNo ? 0.03 : 0.016}
                  />
                  <text
                    x={x}
                    y={y}
                    textAnchor="middle"
                    dominantBaseline="central"
                    fontSize="0.12"
                    fontFamily="IBM Plex Sans, sans-serif"
                    fontWeight="600"
                    fill="#1c1915"
                  >
                    {row.charNo}
                  </text>
                </g>
              );
            })}
          </svg>
        </div>
      </div>
      <div className="legend">
        <span><i className="swatch" /> Balloon</span>
        <span><i className="swatch pass" /> In tolerance</span>
        <span><i className="swatch fail" /> Out of tolerance</span>
        <span>Ctrl + scroll to zoom</span>
      </div>
    </section>
  );
}

function fitZoom(pane: HTMLElement, pageW: number, pageH: number): number {
  return Math.max(36, Math.min((pane.clientWidth - 36) / pageW, (pane.clientHeight - 36) / pageH));
}

function openingZoom(pane: HTMLElement, pageW: number, pageH: number): number {
  const fit = fitZoom(pane, pageW, pageH);
  if (pane.clientWidth < 700) return fit;
  // Open large enough to read balloon numerals. Fit shrinks to the whole sheet.
  return Math.max(120, Math.min(fit, 160));
}

async function extractText(page: PDFPageProxy): Promise<TextBox[]> {
  const content = await page.getTextContent();
  const viewport = page.getViewport({ scale: 1 });
  const items: TextBox[] = [];
  for (const item of content.items) {
    if (!("str" in item) || !item.str.trim()) continue;
    const t = item.transform;
    const size = Math.hypot(t[2], t[3]) || item.height || 8;
    const sizeIn = size / 72;
    const x = t[4] / 72;
    const baselineDown = (viewport.height - t[5]) / 72;
    items.push({
      text: item.str,
      x,
      y: baselineDown - 0.78 * sizeIn,
      w: (item.width || size) / 72,
      h: sizeIn,
    });
  }
  return items;
}
