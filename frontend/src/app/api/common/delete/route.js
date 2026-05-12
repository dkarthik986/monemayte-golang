export const runtime = "nodejs"; // Ensure Node.js runtime for process.env
import { NextResponse } from "next/server";

const baseUrl = process.env.BACKEND_BASE_URL || "http://localhost:8080";

export async function DELETE(req) {
  try {
    const { searchParams } = new URL(req.url);
    const targetUrl = searchParams.get("targetUrl");

    if (!targetUrl) {
      return NextResponse.json(
        { error: "Missing targetUrl in the request" },
        { status: 400 }
      );
    }
 
    let body = null;
    try {
      body = await req.json();
    } catch {
      body = null;
    }
    const authHeader = req.headers.get("authorization");

    const response = await fetch(`${baseUrl}${targetUrl}`, {
      method: "DELETE",
      headers: {
        "Content-Type": "application/json",
          ...(authHeader ? { Authorization: authHeader } : {}),
      },
      body: body ? JSON.stringify(body) : undefined,
    });

    // ✅ Handle 204 No Content
    if (response.status === 204) {
      return NextResponse.json({ success: true }, { status: 200 });
    }

    // Try to parse response body
    let data = null;
    try {
      const text = await response.text();
      data = text ? JSON.parse(text) : null;
    } catch {
      data = null;
    }

    if (!response.ok) {
      const messagesArray = Array.isArray(data?.message)
        ? data.message
        : [data?.message];
      return NextResponse.json(
        { error: messagesArray.filter(Boolean).join(". ") || "Delete failed" },
        { status: response.status }
      );
    } else {
      return NextResponse.json(data || { success: true }, {
        status: response.status,
      });
    }
  } catch (error) {
    console.error("Proxy DELETE error:", error);
    return NextResponse.json(
      { error: "Failed to fetch the target API", details: error.message },
      { status: 500 }
    );
  }
}
