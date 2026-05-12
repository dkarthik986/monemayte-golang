export const runtime = "nodejs";
import { NextResponse } from "next/server";

const baseUrl = process.env.BACKEND_BASE_URL || "http://localhost:8080";

export async function PATCH(req) {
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
    const authHeader = req.headers.get("authorization");

    const response = await fetch(`${baseUrl}${targetUrl}`, {
      method: "PATCH",
      headers: {
        "Content-Type": "application/json",
        ...(authHeader ? { Authorization: authHeader } : {}),
      },
      body: JSON.stringify(body),
    });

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
        { error: messagesArray.filter(Boolean).join(". ") || "Patch failed" },
        { status: response.status }
      );
    }

    return NextResponse.json(data, { status: response.status });
  } catch (error) {
    return NextResponse.json(
      { error: "Failed to fetch the target API", details: error.message },
      { status: 500 }
    );
  }
}
