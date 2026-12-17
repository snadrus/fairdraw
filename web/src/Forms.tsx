import { useEffect, useRef, useState, type MouseEvent } from "react";
import type { Form1, Form2Row, Form3Row, Session } from "./types";

type Tab = "form1" | "form2" | "form3";

type Props = {
  session: Session;
  tab: Tab;
  onTab: (tab: Tab) => void;
  selected: number | null;
  onSelect: (charNo: number) => void;
  onForm1: (form: Form1) => void;
  onForm2: (rows: Form2Row[]) => void;
  onChar: (charNo: number, patch: Record<string, string>) => void;
  onDelete: (charNo: number) => void;
};

const form1Fields: { key: keyof Form1; n: string; label: string; wide?: boolean }[] = [
  { key: "partNumber", n: "1", label: "Part number" },
  { key: "partName", n: "2", label: "Part name" },
  { key: "serialNumber", n: "3", label: "Serial number" },
  { key: "fairIdentifier", n: "4", label: "FAIR identifier" },
  { key: "partRevision", n: "5", label: "Part revision" },
  { key: "drawingNumber", n: "6", label: "Drawing number" },
  { key: "drawingRevision", n: "7", label: "Drawing revision" },
  { key: "additionalChanges", n: "8", label: "Additional changes" },
  { key: "manufacturingProcessRef", n: "9", label: "Manufacturing process ref" },
  { key: "organizationName", n: "10", label: "Organization name" },
  { key: "supplierCode", n: "11", label: "Supplier code" },
  { key: "purchaseOrder", n: "12", label: "Purchase order" },
  { key: "baselinePartNumber", n: "14", label: "Baseline part number" },
  { key: "reason", n: "14", label: "Reason for full / partial FAI", wide: true },
  { key: "verifiedBy", n: "20", label: "Verified by" },
  { key: "verifiedDate", n: "21", label: "Verified date" },
  { key: "reviewedBy", n: "22", label: "Reviewed / approved by" },
  { key: "reviewedDate", n: "23", label: "Reviewed date" },
  { key: "customerApproval", n: "24", label: "Customer approval" },
  { key: "customerApprovalDate", n: "25", label: "Customer approval date" },
  { key: "comments", n: "26", label: "Comments", wide: true },
];

export function Forms(props: Props) {
  const { session, tab, onTab, selected } = props;
  const errors = session.validation.filter((v) => v.level === "error").length;
  const row = session.form3.find((r) => r.charNo === selected) ?? null;

  useEffect(() => {
    if (selected == null) return;
    document.getElementById(`char-${selected}`)?.scrollIntoView({ block: "nearest" });
  }, [selected]);

  return (
    <section className="forms">
      <div className="form-head">
        <div className="tabs" role="tablist">
          <button type="button" className={tab === "form1" ? "on" : ""} onClick={() => onTab("form1")}>
            Form 1
          </button>
          <button type="button" className={tab === "form2" ? "on" : ""} onClick={() => onTab("form2")}>
            Form 2
          </button>
          <button type="button" className={tab === "form3" ? "on" : ""} onClick={() => onTab("form3")}>
            Form 3
          </button>
        </div>
        <div className="counts">
          <span>{session.counts.total} char</span>
          <span><b className="pass">{session.counts.pass}</b> pass</span>
          <span><b className="fail">{session.counts.fail}</b> fail</span>
          <span>{session.counts.pending} open</span>
          {errors > 0 ? <span><b className="fail">{errors}</b> errors</span> : null}
        </div>
      </div>
      <div className="findings">
        {session.validation.length === 0 ? (
          <p>No validation findings.</p>
        ) : (
          session.validation.map((issue, i) => (
            <div key={i} className={issue.level}>
              Form {issue.form} field {issue.field}: {issue.message}
            </div>
          ))
        )}
      </div>
      <div className="pane">
        {tab === "form1" ? <Form1Pane session={session} onForm1={props.onForm1} /> : null}
        {tab === "form2" ? <Form2Pane session={session} onForm2={props.onForm2} /> : null}
        {tab === "form3" ? (
          <Form3Pane
            session={session}
            selected={selected}
            row={row}
            onSelect={props.onSelect}
            onChar={props.onChar}
            onDelete={props.onDelete}
          />
        ) : null}
      </div>
    </section>
  );
}

function Form1Pane({ session, onForm1 }: { session: Session; onForm1: (form: Form1) => void }) {
  const form = session.form1;
  function set<K extends keyof Form1>(key: K, value: Form1[K]) {
    onForm1({ ...form, [key]: value });
  }
  return (
    <div className="grid">
      {form1Fields.map((field) => (
        <div className={field.wide ? "field wide" : "field"} key={field.key}>
          <label htmlFor={`f1-${field.key}`}>
            {field.n} · {field.label}
          </label>
          {field.key === "comments" ? (
            <CommitText
              id={`f1-${field.key}`}
              value={String(form[field.key] ?? "")}
              onCommit={(value) => set(field.key, value)}
              multiline
            />
          ) : (
            <CommitText
              id={`f1-${field.key}`}
              value={String(form[field.key] ?? "")}
              onCommit={(value) => set(field.key, value)}
            />
          )}
        </div>
      ))}
      <div className="field">
        <label htmlFor="f1-type">13 · Detail / assembly</label>
        <select id="f1-type" value={form.faiType} onChange={(e) => set("faiType", e.target.value)}>
          <option value="detail">detail</option>
          <option value="assembly">assembly</option>
        </select>
      </div>
      <div className="field">
        <label htmlFor="f1-scope">14 · Full / partial</label>
        <select id="f1-scope" value={form.faiScope} onChange={(e) => set("faiScope", e.target.value)}>
          <option value="full">full</option>
          <option value="partial">partial</option>
        </select>
      </div>
      <div className="field">
        <label htmlFor="f1-nc">19 · Documented nonconformance</label>
        <select
          id="f1-nc"
          value={form.documentedNonconformance}
          onChange={(e) => set("documentedNonconformance", e.target.value)}
        >
          <option value="no">no</option>
          <option value="yes">yes</option>
        </select>
      </div>
    </div>
  );
}

function Form2Pane({ session, onForm2 }: { session: Session; onForm2: (rows: Form2Row[]) => void }) {
  const rows = session.form2;
  function set(i: number, key: keyof Form2Row, value: string) {
    const next = rows.map((row, idx) => (idx === i ? { ...row, [key]: value } : row));
    onForm2(next);
  }
  return (
    <>
      <table>
        <thead>
          <tr>
            <th>5 Material / process</th>
            <th>6 Specification</th>
            <th>7 Code</th>
            <th>8 Supplier</th>
            <th>9 Approval</th>
            <th>10 Certificate</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((row, i) => (
            <tr key={i}>
              <td><CommitText ariaLabel={`Material ${i + 1}`} value={row.materialOrProcess} onCommit={(value) => set(i, "materialOrProcess", value)} /></td>
              <td><CommitText ariaLabel={`Specification ${i + 1}`} value={row.specification} onCommit={(value) => set(i, "specification", value)} /></td>
              <td><CommitText ariaLabel={`Code ${i + 1}`} value={row.code} onCommit={(value) => set(i, "code", value)} /></td>
              <td><CommitText ariaLabel={`Supplier ${i + 1}`} value={row.supplier} onCommit={(value) => set(i, "supplier", value)} /></td>
              <td>
                <select aria-label={`Approval ${i + 1}`} value={row.customerApproval} onChange={(e) => set(i, "customerApproval", e.target.value)}>
                  <option value="Yes">Yes</option>
                  <option value="No">No</option>
                  <option value="NA">NA</option>
                </select>
              </td>
              <td><CommitText ariaLabel={`Certificate ${i + 1}`} value={row.certificate} onCommit={(value) => set(i, "certificate", value)} /></td>
            </tr>
          ))}
        </tbody>
      </table>
      {rows.length === 0 ? <p className="empty">No materials, processes, or functional tests yet.</p> : null}
      <div className="row-actions" style={{ marginTop: 10 }}>
        <button
          type="button"
          className="ghost"
          onClick={() =>
            onForm2([
              ...rows,
              {
                materialOrProcess: "",
                specification: "",
                code: "",
                supplier: "",
                customerApproval: "NA",
                certificate: "",
                functionalTestProc: "",
                acceptanceReport: "",
                comments: "",
              },
            ])
          }
        >
          Add Form 2 row
        </button>
      </div>
    </>
  );
}

function Form3Pane({
  session,
  selected,
  row,
  onSelect,
  onChar,
  onDelete,
}: {
  session: Session;
  selected: number | null;
  row: Form3Row | null;
  onSelect: (n: number) => void;
  onChar: (n: number, patch: Record<string, string>) => void;
  onDelete: (n: number) => void;
}) {
  return (
    <>
      <table>
        <thead>
          <tr>
            <th className="num">5</th>
            <th>6 Zone</th>
            <th>7</th>
            <th>8 Requirement</th>
            <th>9 Result</th>
            <th>Status</th>
          </tr>
        </thead>
        <tbody>
          {session.form3.map((item) => (
            <tr
              key={item.charNo}
              id={`char-${item.charNo}`}
              className={`${item.passFail} ${selected === item.charNo ? "selected" : ""}`}
              onClick={() => onSelect(item.charNo)}
            >
              <td className="num">{item.charNo}</td>
              <td>{item.referenceLocation.replace("Sh 1 / ", "")}</td>
              <td>{item.designator}</td>
              <td className="req">{item.requirement}</td>
              <td>
                <CommitText
                  className={`result ${item.passFail}`}
                  ariaLabel={`Result for characteristic ${item.charNo}`}
                  value={item.results}
                  onCommit={(value) => onChar(item.charNo, { results: value })}
                  onClick={(e) => e.stopPropagation()}
                />
              </td>
              <td className={`status ${item.passFail}`}>{labelStatus(item.passFail)}</td>
            </tr>
          ))}
        </tbody>
      </table>
      {session.form3.length === 0 ? (
        <p className="empty">No characteristics yet. Run Auto-balloon or click the drawing in Add balloon mode.</p>
      ) : null}
      {row ? <Detail row={row} onChar={onChar} onDelete={onDelete} /> : null}
    </>
  );
}

function Detail({
  row,
  onChar,
  onDelete,
}: {
  row: Form3Row;
  onChar: (n: number, patch: Record<string, string>) => void;
  onDelete: (n: number) => void;
}) {
  const places = row.decimals && row.decimals > 0 ? row.decimals : 3;
  return (
    <div className="detail">
      <h3>
        Characteristic {row.charNo}
        <span className={`status ${row.passFail}`}> · {labelStatus(row.passFail)}</span>
      </h3>
      <div className="limits">
        {fmt(row.nominal, places)} {row.unit || ""} · limits {fmt(row.lowerLimit, places)} to {fmt(row.upperLimit, places)}
        {row.reference ? " · reference" : ""}
      </div>
      <div className="grid">
        <div className="field wide">
          <label htmlFor="req">8 Requirement</label>
          <CommitText id="req" value={row.requirement} onCommit={(value) => onChar(row.charNo, { requirement: value })} />
        </div>
        <div className="field">
          <label htmlFor="des">7 Designator</label>
          <select id="des" value={row.designator} onChange={(e) => onChar(row.charNo, { designator: e.target.value })}>
            <option value="">—</option>
            <option>Critical</option>
            <option>Key</option>
            <option>Major</option>
            <option>Minor</option>
            <option>Flight Safety</option>
          </select>
        </div>
        <div className="field">
          <label htmlFor="tool">10 Tooling</label>
          <CommitText id="tool" value={row.tooling} onCommit={(value) => onChar(row.charNo, { tooling: value })} />
        </div>
        <div className="field">
          <label htmlFor="ncr">11 Nonconformance</label>
          <CommitText id="ncr" value={row.nonconformance} onCommit={(value) => onChar(row.charNo, { nonconformance: value })} />
        </div>
        <div className="field">
          <label htmlFor="loc">6 Reference location</label>
          <CommitText id="loc" value={row.referenceLocation} onCommit={(value) => onChar(row.charNo, { referenceLocation: value })} />
        </div>
        <div className="field wide">
          <label htmlFor="cmt">12 Comments</label>
          <CommitText id="cmt" value={row.comments} onCommit={(value) => onChar(row.charNo, { comments: value })} />
        </div>
      </div>
      <div className="row-actions">
        <button type="button" className="danger" onClick={() => onDelete(row.charNo)}>
          Delete balloon {row.charNo}
        </button>
      </div>
    </div>
  );
}

function CommitText({
  value,
  onCommit,
  id,
  ariaLabel,
  className,
  multiline,
  onClick,
}: {
  value: string;
  onCommit: (value: string) => void;
  id?: string;
  ariaLabel?: string;
  className?: string;
  multiline?: boolean;
  onClick?: (e: MouseEvent) => void;
}) {
  const [text, setText] = useState(value);
  const focused = useRef(false);
  useEffect(() => {
    if (!focused.current) setText(value);
  }, [value]);
  const commit = () => {
    focused.current = false;
    if (text !== value) onCommit(text);
  };
  if (multiline) {
    return (
      <textarea
        id={id}
        aria-label={ariaLabel}
        className={className}
        value={text}
        onClick={onClick}
        onFocus={() => {
          focused.current = true;
        }}
        onChange={(e) => setText(e.target.value)}
        onBlur={commit}
      />
    );
  }
  return (
    <input
      id={id}
      aria-label={ariaLabel}
      className={className}
      value={text}
      onClick={onClick}
      onFocus={() => {
        focused.current = true;
      }}
      onChange={(e) => setText(e.target.value)}
      onBlur={commit}
    />
  );
}

function labelStatus(s: string): string {
  if (s === "pass") return "PASS";
  if (s === "fail") return "FAIL";
  if (s === "na") return "NA";
  return "PENDING";
}

function fmt(v: number | undefined, places: number): string {
  if (v === undefined || Number.isNaN(v)) return "—";
  return v.toFixed(places);
}
