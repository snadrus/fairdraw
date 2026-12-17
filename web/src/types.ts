export type Issue = {
  level: string;
  form: string;
  field: string;
  message: string;
};

export type Counts = {
  total: number;
  pass: number;
  fail: number;
  pending: number;
  na: number;
};

export type IndexRow = {
  partNumber: string;
  partName: string;
  partType: string;
  fairIdentifier: string;
};

export type Form1 = {
  partNumber: string;
  partName: string;
  serialNumber: string;
  fairIdentifier: string;
  partRevision: string;
  drawingNumber: string;
  drawingRevision: string;
  additionalChanges: string;
  manufacturingProcessRef: string;
  organizationName: string;
  supplierCode: string;
  purchaseOrder: string;
  faiType: string;
  faiScope: string;
  baselinePartNumber: string;
  reason: string;
  index: IndexRow[];
  documentedNonconformance: string;
  verifiedBy: string;
  verifiedDate: string;
  reviewedBy: string;
  reviewedDate: string;
  customerApproval: string;
  customerApprovalDate: string;
  comments: string;
};

export type Form2Row = {
  materialOrProcess: string;
  specification: string;
  code: string;
  supplier: string;
  customerApproval: string;
  certificate: string;
  functionalTestProc: string;
  acceptanceReport: string;
  comments: string;
};

export type Form3Row = {
  charNo: number;
  referenceLocation: string;
  designator: string;
  requirement: string;
  nominal?: number;
  lowerLimit?: number;
  upperLimit?: number;
  unit?: string;
  kind: string;
  quantity?: number;
  decimals?: number;
  reference?: boolean;
  results: string;
  passFail: string;
  tooling: string;
  nonconformance: string;
  comments: string;
  balloonX: number;
  balloonY: number;
  anchorX: number;
  anchorY: number;
  balloonR: number;
};

export type Session = {
  id: string;
  sampleId?: string;
  fileName: string;
  mediaType: string;
  pageWidth: number;
  pageHeight: number;
  unit: string;
  hasVectors: boolean;
  form1: Form1;
  form2: Form2Row[];
  form3: Form3Row[];
  validation: Issue[];
  counts: Counts;
};

export type SampleInfo = {
  id: string;
  name: string;
  part: string;
};

export type TextBox = {
  text: string;
  x: number;
  y: number;
  w: number;
  h: number;
};
