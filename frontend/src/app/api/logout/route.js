export const runtime = "nodejs";
import { NextResponse } from "next/server";

export async function POST() {
  try {
    const isProd = process.env.NODE_ENV === "production";

    const res = NextResponse.json(
      { success: true, message: "Tokens removed from cookies" },
      { status: 200 }
    );

    // Delete cookies by expiring them
    res.cookies.delete("jwtToken", {
      path: "/",
      secure: isProd,
      sameSite: "None",
    });

    res.cookies.delete("refreshToken", {
      path: "/",
      secure: isProd,
      sameSite: "None",
    });

    return res;
  } catch (error) {
    console.error("Error deleting cookies:", error);
    return NextResponse.json(
      { error: true, message: "Failed to remove tokens" },
      { status: 500 }
    );
  }
}
