export const runtime = "nodejs"; // ensure Node runtime
import { NextResponse } from "next/server";

const baseUrl = process.env.BACKEND_BASE_URL || "http://localhost:8080";

export async function GET(req) {
  try {
    const url = new URL(req.url);
    const targetUrl = url.searchParams.get("targetUrl");

    if (!targetUrl) {
      return NextResponse.json(
        { error: "Missing targetUrl in the request" },
        { status: 400 }
      );
    }

    const targetEndUrl = baseUrl + decodeURIComponent(targetUrl);

    // ✅ Extract authorization header from the incoming request
    const authHeader = req.headers.get("authorization");

    const response = await fetch(targetEndUrl, {
      method: "GET",
      headers: {
        "Content-Type": "application/json",
        ...(authHeader ? { Authorization: authHeader } : {}), // ✅ forward it if present
      },
    });

    const text = await response.text();
    let data;
    try {
      data = text ? JSON.parse(text) : {};
    } catch {
      data = { message: text };
    }

    if (!response.ok) {
      const messagesArray = Array.isArray(data.message)
        ? data.message
        : [data.message || `Backend request failed with status ${response.status}`];
      return NextResponse.json(
        { error: messagesArray.join(". ") },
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
