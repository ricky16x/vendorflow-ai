import React, { Suspense } from "react";
import type { Metadata } from "next";
import "./globals.css";
import { AppShell } from "@/components/AppShell";

export const metadata: Metadata = {
  title: "VendorFlow AI — Vendor Onboarding",
  description:
    "Explainable vendor onboarding workflow with deterministic validation and Gemini AI document extraction.",
};

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <html lang="en">
      <body className="font-sans antialiased">
        <Suspense fallback={<div className="min-h-screen bg-slate-50" />}>
          <AppShell>{children}</AppShell>
        </Suspense>
      </body>
    </html>
  );
}
