import { cookies } from "next/headers";
import { decodeJwt } from "jose";
import { NextResponse } from "next/server";

export async function GET() {
  const cookieStore = await cookies();
  const jwtToken = cookieStore.get("jwtToken")?.value;
  const refreshToken = cookieStore.get("refreshToken")?.value;

  if (!jwtToken || !refreshToken) {
    return NextResponse.json({ authenticated: false }, { status: 401 });
  }

  try {
    const token = jwtToken.startsWith("Bearer ")
      ? jwtToken.substring(7)
      : jwtToken;
    const payload = decodeJwt(token);
    const expiresAt = payload?.exp ? payload.exp * 1000 : 0;

    if (!expiresAt || Date.now() >= expiresAt) {
      return NextResponse.json({ authenticated: false }, { status: 401 });
    }
  } catch {
    return NextResponse.json({ authenticated: false }, { status: 401 });
  }

  return NextResponse.json({ authenticated: true }, { status: 200 });
}
