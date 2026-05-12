export const runtime = "nodejs";
import { NextResponse } from "next/server";

const baseUrl = process.env.BACKEND_BASE_URL || "http://localhost:8080";

export async function POST(req) {
  try {
    const body = await req.json();

    const targetUrl = `${baseUrl}/api/auth/login`;

    const response = await fetch(targetUrl, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });

    const text = await response.text();

    let data;
    try {
      data = text ? JSON.parse(text) : {};
    } catch {
      data = { message: text };
    }

    if (!response.ok) {
      return NextResponse.json(
        {
          error: true,
          status: response.status,
          message: data?.message || "Login failed",
        },
        { status: response.status }
      );
    }

    const res = NextResponse.json(data);

    res.cookies.set("jwtToken", data.jwtToken, {
      httpOnly: true,
      secure: false,
      sameSite: "Lax",
      path: "/",
      maxAge: 60 * 60 * 24 * 7,
    });

    res.cookies.set("refreshToken", data.refreshToken, {
      httpOnly: true,
      secure: false,
      sameSite: "Lax",
      path: "/",
      maxAge: 60 * 60 * 24 * 7,
    });

    return res;
  } catch (error) {
    console.error("Login route error:", error);
    return NextResponse.json(
      { error: true, message: "Failed to login" },
      { status: 500 }
    );
  }
}
