"use client";
import { useEffect, useState, useRef } from "react";

const useJwtToken = () => {
  const [jwtToken, setJwtToken] = useState(null);
  const fetchedRef = useRef(false); // ✅ useRef instead of state

  useEffect(() => {
    if (fetchedRef.current) return; // ✅ ensures only one fetch
    fetchedRef.current = true;

    const fetchToken = async () => {
      try {
        const res = await fetch("/api/token", { cache: "no-store" });
        if (!res.ok) throw new Error("Failed to fetch token");
        const data = await res.json();
        setJwtToken(data.jwtToken || null);
      } catch (error) {
        console.error("JWT token fetch error:", error);
      }
    };

    fetchToken();
  }, []);

  return jwtToken;
};

export default useJwtToken;
