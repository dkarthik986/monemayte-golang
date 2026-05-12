"use client";

import { useEffect, useState } from "react";
import { usePathname, useRouter } from "next/navigation";
import Layout from "@/components/layouts/layouts";

export default function AuthWrapper({ children }) {
  const pathname = usePathname();
  const router = useRouter();
  const [isReady, setIsReady] = useState(false);
  const [isAuthenticated, setIsAuthenticated] = useState(false);

  const hideHeaderRoutes = ["","/", "/forgot-password", "/reset-password", "/AccessDenied"];
  const normalizedPath = pathname?.replace(/\/$/, "") || "";
  const hideHeader = hideHeaderRoutes.includes(normalizedPath);

  useEffect(() => {
    let active = true;

    const checkAuth = async () => {
      try {
        // ✅ Include credentials so cookies are sent
        const res = await fetch("/api/checkAuth", {
          method: "GET",
          cache: "no-store",
          credentials: "include",  
        });

        if (!res.ok) throw new Error("Unauthorized");
 
        const data = await res.json();
        if (active) {
          setIsAuthenticated(data.authenticated);
        }
      } catch (err) {
        if (active) {
          console.warn("❌ Auth check failed:", err.message);
          setIsAuthenticated(false);
        }
      } finally {
        if (active) setIsReady(true);
      }
    };

    checkAuth();

    return () => {
      active = false;
    };
  }, [pathname]);

  // ✅ Only redirect after state is stable
  useEffect(() => {
    if (isReady && !isAuthenticated && !hideHeader) {
      
      console.log("🔁 Redirecting because not authenticated");
      router.replace("/AccessDenied");
    }
  }, [isReady, isAuthenticated, hideHeader, router]);

  if (!isReady) {
    return (
      <div className="flex items-center justify-center min-h-screen">
        <p>Loading...</p>
      </div>
    );
  }

  return hideHeader ? children : <Layout>{children}</Layout>;
}
