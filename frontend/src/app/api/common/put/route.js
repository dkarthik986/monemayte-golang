export const runtime = "nodejs"; // Ensure Node.js runtime for process.env
import { NextResponse } from "next/server";

const baseUrl = process.env.BACKEND_BASE_URL || "http://localhost:8080";

export async function PUT(req) {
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
    // ✅ Extract Authorization header from frontend request
    const authHeader = req.headers.get("authorization");

    // ✅ Forward request to backend (include Authorization if exists)
    const response = await fetch(`${baseUrl}${targetUrl}`, {
      method: "PUT",
      headers: {
        "Content-Type": "application/json",
        ...(authHeader ? { Authorization: authHeader } : {}), // ✅ Forward token
      },
      body: JSON.stringify(body),
    });

    // Try parsing backend response safely
    let data;
    try {
      data = await response.json();
    } catch {
      data = { message: "Invalid JSON response from backend" };
    }

    if (!response.ok) {
      const messagesArray = Array.isArray(data.message)
        ? data.message
        : [data.message];
      return NextResponse.json(
        { error: messagesArray.join(". ") },
        { status: response.status }
      );
    }

    return NextResponse.json(data, { status: response.status });
  } catch (error) {
    console.error("Proxy PUT error:", error);
    return NextResponse.json(
      { error: "Proxy PUT failed", details: error.message },
      { status: 500 }
    );
  }
}
