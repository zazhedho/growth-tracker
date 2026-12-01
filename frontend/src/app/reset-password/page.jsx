import { connection } from "next/server";
import ResetPassword from "../../components/auth/ResetPassword";

export default async function ResetPasswordPage() {
  await connection();
  return <ResetPassword />;
}
