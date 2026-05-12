import { NextResponse } from "next/server";
import { decodeJwt } from "jose";

export async function GET(request) {
  const rawToken = request.cookies.get("jwtToken")?.value;
  if (!rawToken) {
    return NextResponse.json({ error: "Unauthenticated" }, { status: 401 });
  }

  try {
    const token = rawToken.startsWith("Bearer ")
      ? rawToken.substring(7)
      : rawToken;
    const payload = decodeJwt(token);

    return NextResponse.json({ user: payload });
  } catch {
    return NextResponse.json({ error: "Invalid token" }, { status: 401 });
  }
}
