"use client";

import { useParams } from "next/navigation";
import { SandboxProvider } from "@/components/Sandbox";
import Shell from "@/components/Shell";

export default function TenantLayout({ children }: { children: React.ReactNode }) {
  const { tenant } = useParams<{ tenant: string }>();
  return (
    <SandboxProvider tenant={tenant}>
      <Shell>{children}</Shell>
    </SandboxProvider>
  );
}
