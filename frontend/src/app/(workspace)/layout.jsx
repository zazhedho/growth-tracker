import { headers } from "next/headers";
import Dashboard from "../../components/dashboard/Dashboard";

export default async function WorkspaceLayout({ children }) {
  const nonce = (await headers()).get("x-nonce");
  return <Dashboard nonce={nonce}>{children}</Dashboard>;
}
