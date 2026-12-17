import { useEffect, useState } from "react";
import * as api from "./api";
import { Forms } from "./Forms";
import type { Form1, Form2Row, SampleInfo, Session, TextBox } from "./types";
import { Viewer } from "./Viewer";

type Tab = "form1" | "form2" | "form3";

export function App() {
  const [samples, setSamples] = useState<SampleInfo[]>([]);
  const [session, setSession] = useState<Session | null>(null);
  const [tab, setTab] = useState<Tab>("form3");
  const [selected, setSelected] = useState<number | null>(null);
  const [tool, setTool] = useState<"pan" | "add">("pan");
  const [error, setError] = useState("");
  const [note, setNote] = useState("");
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    api.listSamples().then(setSamples).catch((err: Error) => setError(err.message));
    api
      .openSample("actuator-bracket", "pdf")
      .then((next) => {
        setSession(next);
        const fail = next.form3.find((row) => row.passFail === "fail");
        setSelected(fail?.charNo ?? next.form3[0]?.charNo ?? null);
        setNote("Sample actuator bracket. One thickness is intentionally out of tolerance.");
      })
      .catch((err: Error) => setError(err.message));
  }, []);

  function adopt(next: Session, message?: string) {
    setSession(next);
    setError("");
    if (message) setNote(message);
    setSelected((current) => {
      if (current != null && next.form3.some((row) => row.charNo === current)) return current;
      const fail = next.form3.find((row) => row.passFail === "fail");
      return fail?.charNo ?? next.form3[0]?.charNo ?? null;
    });
  }

  async function run(action: () => Promise<Session>, message?: string) {
    setBusy(true);
    try {
      adopt(await action(), message);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Request failed");
    } finally {
      setBusy(false);
    }
  }

  async function open(id: string) {
    setTool("pan");
    const name = samples.find((s) => s.id === id)?.name ?? id;
    await run(() => api.openSample(id, "pdf"), `Opened ${name}. Demonstration results include one out-of-tolerance characteristic.`);
  }

  async function onUpload(file: File) {
    setBusy(true);
    try {
      adopt(await api.uploadDrawing(file), `Loaded ${file.name}.`);
      setTool("pan");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Upload failed");
    } finally {
      setBusy(false);
    }
  }

  async function exportFile(kind: "zip" | "xlsx" | "pdf") {
    if (!session) return;
    setBusy(true);
    try {
      const names = {
        zip: "as9102-package.zip",
        xlsx: "as9102-revc.xlsx",
        pdf: "ballooned.pdf",
      };
      await api.download(`/api/sessions/${session.id}/export/${kind}`, names[kind]);
      setNote(`Downloaded ${names[kind]}.`);
      setError("");
    } catch (err) {
      setError(err instanceof Error ? err.message : "Export failed");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="app">
      <header className="topbar">
        <div className="brand">
          <strong>FAIRDRAW</strong>
          <span>AS9102 Rev C</span>
        </div>
        <div className="samples">
          {samples.map((sample) => (
            <button
              key={sample.id}
              type="button"
              className={session?.sampleId === sample.id ? "active" : ""}
              onClick={() => open(sample.id)}
              disabled={busy}
            >
              {sample.name}
            </button>
          ))}
          <label className="file-btn">
            Upload drawing
            <input
              type="file"
              accept=".pdf,.svg,.png,.jpg,.jpeg,application/pdf,image/svg+xml,image/png,image/jpeg"
              onChange={(e) => {
                const file = e.target.files?.[0];
                e.target.value = "";
                if (file) void onUpload(file);
              }}
            />
          </label>
        </div>
        <div className="grow" />
        <div className="tools">
          <button type="button" disabled={!session || busy} onClick={() => session && run(() => api.reballoon(session.id), "Balloons rebuilt from the drawing text.")}>
            Auto-balloon
          </button>
          <button
            type="button"
            className={tool === "add" ? "active" : ""}
            disabled={!session}
            onClick={() => setTool((t) => (t === "add" ? "pan" : "add"))}
          >
            Add balloon
          </button>
          <button type="button" className="primary" disabled={!session || busy} onClick={() => exportFile("zip")}>
            Export package
          </button>
          <button type="button" disabled={!session || busy} onClick={() => exportFile("xlsx")}>
            Workbook
          </button>
          <button type="button" disabled={!session || busy} onClick={() => exportFile("pdf")}>
            Ballooned PDF
          </button>
        </div>
      </header>
      {error ? <div className="banner error">{error}</div> : note ? <div className="banner">{note}</div> : null}
      {session ? (
        <main className="workspace">
          <Viewer
            session={session}
            selected={selected}
            tool={tool}
            onSelect={(charNo) => {
              setSelected(charNo);
              setTab("form3");
            }}
            onMove={(charNo, x, y) => run(() => api.moveBalloon(session.id, charNo, x, y))}
            onAdd={(x, y) => run(() => api.addBalloon(session.id, x, y, ""), "Added a balloon. Enter its requirement in Form 3.")}
            onTexts={(items: TextBox[]) => run(() => api.postTexts(session.id, items), "Read drawing text in the browser and ballooned it.")}
            onError={setError}
          />
          <Forms
            session={session}
            tab={tab}
            onTab={setTab}
            selected={selected}
            onSelect={(charNo) => {
              setSelected(charNo);
              setTab("form3");
            }}
            onForm1={(form: Form1) => run(() => api.saveForm1(session.id, form))}
            onForm2={(rows: Form2Row[]) => run(() => api.saveForm2(session.id, rows))}
            onChar={(charNo, patch) => run(() => api.patchChar(session.id, charNo, patch))}
            onDelete={(charNo) => run(() => api.deleteBalloon(session.id, charNo), `Removed balloon ${charNo}.`)}
          />
        </main>
      ) : (
        <p className="empty">Opening the actuator bracket…</p>
      )}
    </div>
  );
}
