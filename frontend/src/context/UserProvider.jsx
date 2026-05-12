"use client";
import React, { createContext, useState, useEffect } from "react";

export const UserContext = createContext({
  user: null,
  refreshUser: () => {}, // This is a placeholder for the actual function
});

export default function UserProvider({ children }) {
  const [user, setUser] = useState(null);
  const [loading, setLoading] = useState(true);

  // Function to fetch user info from API
  const fetchUser = async () => {
    try {
      const res = await fetch("/api/me");
      if (res.ok) {
        const data = await res.json();
        console.log("Fetched user data:", data); // Debug log
        setUser(data);
      } else {
        setUser(null); // Handle if the user doesn't exist
      }
    } catch (e) {
      setUser(null); // In case of error, clear the user
    } finally {
      setLoading(false); // Stop loading state after fetch attempt
    }
  };

  useEffect(() => {
    fetchUser(); // Automatically fetch user info when the component is mounted
  }, []);

  // Provide `user` and `refreshUser` function to the context
  return (
    <UserContext.Provider value={{ user, refreshUser: fetchUser }}>
      {loading ? <></> : children}
    </UserContext.Provider>
  );
}
