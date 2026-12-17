import type { Form1, Form2Row, SampleInfo, Session, TextBox } from "./types";

async function parseError(res: Response): Promise<string> {
  const text = await res.text();
  try {
    const body = JSON.parse(text) as { error?: string };
    return body.error || text || res.statusText;
  } catch {
    return text || res.statusText;
  }
}

async function send<T>(method: string, url: string, body?: unknown): Promise<T> {
  const res = await fetch(url, {
    method,
    headers: body === undefined ? undefined : { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  });
  if (!res.ok) throw new Error(await parseError(res));
  return (await res.json()) as T;
}

export function listSamples(): Promise<SampleInfo[]> {
  return send("GET", "/api/samples");
}

export function openSample(sampleId: string, format = "pdf"): Promise<Session> {
  return send("POST", "/api/sessions", { sampleId, format, demo: true });
}

export function uploadDrawing(file: File): Promise<Session> {
  const data = new FormData();
  data.append("file", file);
  return fetch("/api/uploads", { method: "POST", body: data }).then(async (res) => {
    if (!res.ok) throw new Error(await parseError(res));
    return (await res.json()) as Session;
  });
}

export function saveForm1(id: string, form1: Form1): Promise<Session> {
  return send("PUT", `/api/sessions/${id}/form1`, form1);
}

export function saveForm2(id: string, rows: Form2Row[]): Promise<Session> {
  return send("PUT", `/api/sessions/${id}/form2`, rows);
}

export function patchChar(
  id: string,
  charNo: number,
  patch: Record<string, string>,
): Promise<Session> {
  return send("PATCH", `/api/sessions/${id}/characteristics/${charNo}`, patch);
}

export function addBalloon(id: string, x: number, y: number, requirement: string): Promise<Session> {
  return send("POST", `/api/sessions/${id}/balloons`, { x, y, requirement });
}

export function moveBalloon(id: string, charNo: number, x: number, y: number): Promise<Session> {
  return send("PATCH", `/api/sessions/${id}/balloons/${charNo}`, { x, y });
}

export function deleteBalloon(id: string, charNo: number): Promise<Session> {
  return send("DELETE", `/api/sessions/${id}/balloons/${charNo}`);
}

export function reballoon(id: string): Promise<Session> {
  return send("POST", `/api/sessions/${id}/reballoon`);
}

export function postTexts(id: string, items: TextBox[]): Promise<Session> {
  return send("POST", `/api/sessions/${id}/texts`, { items });
}

export async function download(url: string, filename: string): Promise<void> {
  const res = await fetch(url);
  if (!res.ok) throw new Error(await parseError(res));
  const blob = await res.blob();
  const href = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = href;
  a.download = filename;
  document.body.appendChild(a);
  a.click();
  a.remove();
  URL.revokeObjectURL(href);
}
