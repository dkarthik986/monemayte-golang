export const runtime = "nodejs"; // Ensure Node.js runtime
import { NextResponse } from "next/server";

const baseUrl = process.env.BACKEND_BASE_URL || "http://localhost:8080";

export async function POST(req) {
  try {
    const { searchParams } = new URL(req.url);
    const targetUrl = searchParams.get("targetUrl");

    if (!targetUrl) {
      return NextResponse.json(
        { error: "Missing targetUrl in the request" },
        { status: 400 }
      );
    }

    const body = await req.json();

    // ✅ Extract Authorization header from client request
    const authHeader = req.headers.get("authorization");

    // ✅ Forward to backend (include Authorization header if available)
    const response = await fetch(`${baseUrl}${targetUrl}`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        ...(authHeader ? { Authorization: authHeader } : {}), // ✅ Forward header
      },
      body: JSON.stringify(body),
    });

    const text = await response.text();

    let data;
    try {
      data = text ? JSON.parse(text) : {};
    } catch {
      data = { message: text || "Invalid response from backend" };
    }

    // ✅ Forward backend response (keep same status)
    return NextResponse.json(data, { status: response.status });
  } catch (error) {
    console.error("Proxy POST error:", error);
    return NextResponse.json(
      { error: "Proxy failed", details: error.message },
      { status: 500 }
    );
  }
}
