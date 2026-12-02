export interface DemoPreset {
  id: string;
  label: string;
  description: string;
  expectedOutcome: "APPROVED" | "PENDING";
  company_name: string;
  contact_person: string;
  email: string;
  country: string;
  tax_id: string;
  registration_number: string;
  bank_account_holder: string;
  bank_account_number: string;
}

export const DEMO_PRESETS: DemoPreset[] = [
  {
    id: "happy-path",
    label: "Scenario 1: Happy Path (Approved)",
    description: "Complete details, valid India GSTIN, matching bank account holder. Upload both demo PDFs.",
    expectedOutcome: "APPROVED",
    company_name: "Northstar Office Supplies Pvt Ltd",
    contact_person: "Asha Mehta",
    email: "asha@northstar-demo.test",
    country: "IN",
    tax_id: "27ABCDE1234F1Z5",
    registration_number: "U74999MH2020PTC123456",
    bank_account_holder: "Northstar Office Supplies Pvt Ltd",
    bank_account_number: "DEMO-ACCT-0001",
  },
  {
    id: "missing-doc",
    label: "Scenario 2: Missing Tax Certificate (Pending)",
    description: "Valid details, but omit the Tax Certificate PDF to trigger a PENDING follow-up request.",
    expectedOutcome: "PENDING",
    company_name: "BluePeak Logistics Pvt Ltd",
    contact_person: "Vikram Rao",
    email: "vikram@bluepeak-demo.test",
    country: "IN",
    tax_id: "29ABCDE1234F1Z2",
    registration_number: "U63000KA2021PTC098765",
    bank_account_holder: "BluePeak Logistics Pvt Ltd",
    bank_account_number: "DEMO-ACCT-0002",
  },
  {
    id: "name-mismatch",
    label: "Scenario 3: Bank Holder Mismatch (Pending)",
    description: "Bank account holder differs from legal company name, flagging manual verification.",
    expectedOutcome: "PENDING",
    company_name: "Crestline Manufacturing Inc",
    contact_person: "Elena Cruz",
    email: "elena@crestline-demo.test",
    country: "US",
    tax_id: "12-3456789",
    registration_number: "DE-8841209",
    bank_account_holder: "Elena Cruz Personal Holdings",
    bank_account_number: "DEMO-ACCT-0003",
  },
  {
    id: "invalid-tax-id",
    label: "Scenario 4: Invalid Tax ID Format (Pending)",
    description: "Submitted tax ID fails India GSTIN format validation.",
    expectedOutcome: "PENDING",
    company_name: "Horizon Traders Pvt Ltd",
    contact_person: "Karan Shah",
    email: "karan@horizon-demo.test",
    country: "IN",
    tax_id: "INVALID-TAX-99",
    registration_number: "U51909MH2019PTC445566",
    bank_account_holder: "Horizon Traders Pvt Ltd",
    bank_account_number: "DEMO-ACCT-0004",
  },
];
