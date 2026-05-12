import { NextResponse } from "next/server";
import { cookies } from "next/headers";

export async function GET() {
  // ✅ Await cookies() in Next.js 15+
  const cookieStore = await cookies();
  const jwtToken = cookieStore.get("jwtToken")?.value || null;

  return NextResponse.json({ jwtToken });
}
