"use client";
import { useState, useEffect } from "react";
import { useRouter } from "next/navigation";
import { faBars, faChevronDown } from "@fortawesome/free-solid-svg-icons";
import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";
import Sidebar from "./sidebar";

import JWTToken from "@/hooks/useJwtToken";
import { ToastContainer, toast } from "react-toastify";

// Add this import to decode JWT
import { jwtDecode } from "jwt-decode";

export default function Layout({ children }) {
  const [isSidebarOpen, setSidebarOpen] = useState(true);
  const [showDropdown, setShowDropdown] = useState(false);
  const [loading, setLoading] = useState(false);
  const router = useRouter();

  const [role, setRole] = useState("");
  const [username, setUsername] = useState("");

  const jwtToken = JWTToken();

  useEffect(() => {
    try {
      if (jwtToken) {
        const decoded = jwtDecode(jwtToken);
        setUsername(decoded?.fullName || "User");
        setRole(decoded?.role || "");
      }
    } catch (err) {
      console.error("Invalid token", err);
    }
  }, [jwtToken]);

  const handleLogout = async (e) => {
    e.preventDefault();
    setLoading(true);

    try {
      const response = await fetch(
        `/api/logout?targetUrl=${encodeURIComponent(`/api/auth/logout`)}`,
        {
          method: "POST",
          headers: {
            "Content-Type": "application/json",
            Authorization: jwtToken,
          },
        }
      );

      const data = await response.json();

      if (!response.ok) {
        toast.error(data.error || "Something went wrong, try again.");
      } else {
        toast.success(data.message || "Logout successfully!");
        router.push("/");
      }
    } catch (err) {
      toast.error(err || "Something went wrong, try again.");
    } finally {
      setLoading(false);
      setShowDropdown(false);
    }
  };

  return (
    <div className="flex min-h-screen">
      <Sidebar isSidebarOpen={isSidebarOpen} role={role} />

      <div className="flex-1 flex flex-col">
        <header className="bg-white shadow-md p-4 flex items-center justify-between">
          <button
            className="text-gray-700"
            onClick={() => setSidebarOpen(!isSidebarOpen)}
          >
            <FontAwesomeIcon icon={faBars} size="lg" />
          </button>

          <div className="relative">
            <button
              onClick={() => setShowDropdown(!showDropdown)}
              className="flex items-center gap-2 text-gray-700 font-medium"
              disabled={loading}
            >
              <span>{username}</span>
              <FontAwesomeIcon icon={faChevronDown} />
            </button>

            {showDropdown && (
              <div className="absolute right-0 mt-2 w-40 bg-white rounded-md shadow-lg z-50">
                <button
                  onClick={handleLogout}
                  className="block w-full text-left px-4 py-2 text-sm text-gray-700 hover:bg-gray-100"
                  disabled={loading}
                >
                  {loading ? "Logging out..." : "Logout"}
                </button>
              </div>
            )}
          </div>
        </header>

        <main className="p-6 bg-gray-100 flex-1 overflow-auto">{children}</main>
      </div>

      <ToastContainer />
    </div>
  );
}
