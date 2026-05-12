"use client";
import { useState, useEffect } from "react";
import JWTToken from "@/hooks/useJwtToken";
import { ToastContainer, toast } from "react-toastify";
import { jwtDecode } from "jwt-decode";

export default function AgentList() {
  const [mainUser, setMainUser] = useState({});
  const jwtToken = JWTToken();

  useEffect(() => {
    try {
      if (jwtToken) {
        const decoded = jwtDecode(jwtToken);
        setMainUser(decoded || {});
      }
    } catch (err) {
      console.error("Invalid token", err);
    }
  }, [jwtToken]);

  const [agents, setAgents] = useState([]);
  const [selectedIds, setSelectedIds] = useState([]);
  const [modalType, setModalType] = useState(null);
  const [formData, setFormData] = useState({
    name: "",
    mobileNumber: "",
    address: "",
  });
  const [errors, setErrors] = useState({});
  const [deleteConfirmText, setDeleteConfirmText] = useState("");
  const [loading, setLoading] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [deleting, setDeleting] = useState(false);
  const [search, setSearch] = useState("");
  const [showActions, setShowActions] = useState(false);

  // ✅ Fetch agents from API
  const fetchAllAgents = async () => {
    try {
      setLoading(true);
      const response = await fetch(
        `/api/common/get?targetUrl=${encodeURIComponent(`/api/agents/getAll`)}`,
        {
          method: "GET",
          headers: {
            "Content-Type": "application/json",
            Authorization: jwtToken,
          },
        }
      );
      const result = await response.json();
      if (response.ok) {
        setAgents(result);
      } else {
        toast.error(result.error || "Something went wrong, try again.");
      }
    } catch (err) {
      toast.error(err.message || "Something went wrong, try again.");
      setErrors({ api: err.message });
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (jwtToken) {
      fetchAllAgents();
    }
  }, [jwtToken]);

  // Close actions dropdown when clicking outside
  useEffect(() => {
    const handleClickOutside = (e) => {
      if (showActions && !e.target.closest('.actions-dropdown')) {
        setShowActions(false);
      }
    };
    document.addEventListener('click', handleClickOutside);
    return () => document.removeEventListener('click', handleClickOutside);
  }, [showActions]);

  const resetForm = () => {
    setFormData({ name: "", mobileNumber: "", address: "" });
    setErrors({});
    setDeleteConfirmText("");
  };

  const closeModal = () => {
    setModalType(null);
    resetForm();
    setShowActions(false);
  };

  const handleChange = (e) => {
    let value = e.target.value;
    if (e.target.name === "mobileNumber") {
      value = value.replace(/\D/g, "");
    }
    setFormData({ ...formData, [e.target.name]: value });
  };

  // ✅ Save (Add/Edit)
  const handleSubmit = async (e) => {
    e.preventDefault();
    const newErrors = {};
    if (!formData.name.trim()) newErrors.name = "Name is required";
    if (!formData.mobileNumber.trim()) {
      newErrors.mobileNumber = "Mobile number is required";
    } else if (!/^\d{10}$/.test(formData.mobileNumber)) {
      newErrors.mobileNumber = "Mobile number must be exactly 10 digits";
    }
    if (!formData.address.trim()) newErrors.address = "Address is required";
    if (Object.keys(newErrors).length) return setErrors(newErrors);

    // Note: We extract orgId and branchId from mainUser but DON'T send to API
    // This is just for internal tracking/logging if needed
    const userContext = {
      organizationId: mainUser.orgId,
      branchId: mainUser.branchId,
    };

    console.log("User context:", userContext); // For debugging/logging purposes

    try {
      setSubmitting(true);
      let response;
      if (modalType === "edit" && selectedIds.length === 1) {
        const agent = agents.find((a) => a.id === selectedIds[0]);
        response = await fetch(
          `/api/common/put?targetUrl=${encodeURIComponent(
            `/api/agents/update/${agent.id}`
          )}`,
          {
            method: "PUT",
            headers: {
              "Content-Type": "application/json",
              Authorization: jwtToken,
            },
            body: JSON.stringify({ ...formData, id: agent.id }),
          }
        );
      } else {
        response = await fetch(
          `/api/common/post?targetUrl=${encodeURIComponent(
            `/api/agents/create`
          )}`,
          {
            method: "POST",
            headers: {
              "Content-Type": "application/json",
              Authorization: jwtToken,
            },
            body: JSON.stringify(formData),
          }
        );
      }

      const result = await response.json();
      if (response.ok) {
        toast.success(result.message || "Agent added successfully!");
        fetchAllAgents();
        closeModal();
      } else {
        toast.error(result.error || "Something went wrong, try again.");
      }
    } catch (err) {
      toast.error(err.message || "Something went wrong, try again.");
    } finally {
      setSubmitting(false);
    }
  };

  // ✅ Delete selected agents
  const confirmDelete = async () => {
    try {
      setDeleting(true);
      let response;
      for (const id of selectedIds) {
        response = await fetch(
          `/api/common/delete?targetUrl=${encodeURIComponent(
            `/api/agents/delete/${id}`
          )}`,
          {
            method: "DELETE",
            headers: {
              "Content-Type": "application/json",
              Authorization: jwtToken,
            },
          }
        );
      }
      const result = await response.json();
      if (response.ok) {
        toast.success(result.message || "Agent deleted successfully!");
        fetchAllAgents();
        setSelectedIds([]);
        closeModal();
      } else {
        toast.error(result.error || "Something went wrong, try again.");
      }
    } catch (err) {
      toast.error(err.message || "Something went wrong, try again.");
      setErrors({ api: err.message });
    } finally {
      setDeleting(false);
    }
  };

  // ✅ Table checkbox handling
  const toggleCheckbox = (id) =>
    setSelectedIds((prev) =>
      prev.includes(id) ? prev.filter((i) => i !== id) : [...prev, id]
    );

  const toggleSelectAll = () =>
    setSelectedIds(
      selectedIds.length === agents.length ? [] : agents.map((a) => a.id)
    );

  // ✅ Search filter (only by name and mobile number)
  const filteredAgents = agents.filter((a) => {
    if (!search.trim()) return true;
    const name = a.name?.toLowerCase() || "";
    const mobile = a.mobileNumber?.toLowerCase() || "";
    return (
      name.includes(search.toLowerCase()) ||
      mobile.includes(search.toLowerCase())
    );
  });

  const selectedAgents = agents.filter((a) => selectedIds.includes(a.id));

  return (
    <div className="min-h-screen p-6 bg-white">
      <h1 className="text-lg font-semibold mb-4">Agent List</h1>

      {errors.api && <p className="text-red-500 mb-2">{errors.api}</p>}

      <div className="flex justify-between mb-4">
        <input
          type="text"
          placeholder="Search by name or mobile number"
          value={search}
          onChange={(e) => setSearch(e.target.value)}
          className="border border-gray-300 px-3 py-2 rounded w-1/3"
          disabled={loading}
        />
        <div className="flex items-center gap-2">
          {selectedIds.length > 0 && (
            <div className="relative actions-dropdown">
              <button 
                className="bg-gray-200 px-3 py-1 rounded hover:bg-gray-300 transition-colors"
                onClick={(e) => {
                  e.stopPropagation();
                  setShowActions(!showActions);
                }}
              >
                Actions ▾
              </button>
              {showActions && (
                <div className="absolute bg-white shadow-lg border border-gray-300 mt-1 right-0 w-32 z-10 rounded">
                  {selectedIds.length === 1 && (
                    <button
                      className="w-full text-left px-3 py-2 hover:bg-gray-100 transition-colors"
                      onClick={() => {
                        const agent = agents.find((a) => a.id === selectedIds[0]);
                        setFormData(agent);
                        setModalType("edit");
                        setShowActions(false);
                      }}
                    >
                      <i className="fa-solid fa-pen-to-square text-xs me-1 text-blue-500"></i>{" "}
                      Edit
                    </button>
                  )}
                  <button
                    className="w-full text-left px-3 py-2 hover:bg-gray-100 transition-colors"
                    onClick={() => {
                      setModalType("delete");
                      setShowActions(false);
                    }}
                  >
                    <i className="fa-solid fa-trash text-xs me-1 text-red-500"></i>{" "}
                    Delete
                  </button>
                </div>
              )}
            </div>
          )}
          <button
            className="bg-blue-600 text-white px-4 py-2 rounded hover:bg-blue-700 transition-colors disabled:bg-blue-300 disabled:cursor-not-allowed"
            onClick={() => setModalType("add")}
            disabled={loading}
          >
            + Add Agent
          </button>
        </div>
      </div>

      {/* Table */}
      <div className="overflow-x-auto">
        <table className="min-w-full bg-white border border-gray-200 rounded listtable">
          <thead className="bg-gray-100">
            <tr>
              <th className="border p-2 text-center">
                <input
                  type="checkbox"
                  checked={agents.length > 0 && selectedIds.length === agents.length}
                  onChange={toggleSelectAll}
                  disabled={loading || agents.length === 0}
                />
              </th>
              <th className="border p-2 text-left">S.No</th>
              <th className="border p-2 text-left">Name</th>
              <th className="border p-2 text-left">Mobile Number</th>
              <th className="border p-2 text-left">Address</th>
            </tr>
          </thead>
          <tbody>
            {loading ? (
              // Skeleton loader
              [...Array(5)].map((_, index) => (
                <tr key={index} className="animate-pulse">
                  <td className="border p-2 text-center">
                    <div className="h-4 w-4 bg-gray-200 rounded mx-auto"></div>
                  </td>
                  <td className="border p-2">
                    <div className="h-4 bg-gray-200 rounded w-8"></div>
                  </td>
                  <td className="border p-2">
                    <div className="h-4 bg-gray-200 rounded w-32"></div>
                  </td>
                  <td className="border p-2">
                    <div className="h-4 bg-gray-200 rounded w-24"></div>
                  </td>
                  <td className="border p-2">
                    <div className="h-4 bg-gray-200 rounded w-48"></div>
                  </td>
                </tr>
              ))
            ) : filteredAgents.length > 0 ? (
              filteredAgents.map((agent, index) => (
                <tr key={agent.id} className="hover:bg-gray-50 transition-colors">
                  <td className="border p-2 text-center">
                    <input
                      type="checkbox"
                      checked={selectedIds.includes(agent.id)}
                      onChange={() => toggleCheckbox(agent.id)}
                    />
                  </td>
                  <td className="border p-2">{index + 1}</td>
                  <td className="border p-2">{agent.name}</td>
                  <td className="border p-2">{agent.mobileNumber}</td>
                  <td className="border p-2">{agent.address}</td>
                </tr>
              ))
            ) : agents.length > 0 ? (
              <tr>
                <td colSpan="5" className="text-center p-8 text-gray-500">
                  <i className="fa-solid fa-search text-3xl mb-2 text-gray-300"></i>
                  <p>No agents found matching your search.</p>
                </td>
              </tr>
            ) : (
              <tr>
                <td colSpan="5" className="text-center p-8 text-gray-500">
                  <i className="fa-solid fa-user-tie text-3xl mb-2 text-gray-300"></i>
                  <p>No agents available. Add your first agent!</p>
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>

      {/* Add / Edit Modal */}
      {(modalType === "add" || modalType === "edit") && (
        <div
          className="fixed inset-0 bg-opacity-50 flex justify-center items-center z-50 p-4"
           style={{ background: "rgba(1, 1, 1, 0.52)" }}
          onClick={(e) => {
            if (e.target === e.currentTarget && !submitting) closeModal();
          }}
        >
          <div className="bg-white rounded-lg p-6 w-full max-w-md shadow-xl">
            <h2 className="text-lg font-semibold mb-4">
              {modalType === "edit" ? "Edit Agent" : "Add Agent"}
            </h2>
            <form onSubmit={handleSubmit} className="space-y-4">
              <div>
                <label className="block font-medium mb-1">
                  Name <span className="text-red-500">*</span>
                </label>
                <input
                  type="text"
                  name="name"
                  value={formData.name}
                  onChange={handleChange}
                  className="border border-gray-300 p-2 w-full rounded focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                  disabled={submitting}
                  autoFocus
                />
                {errors.name && (
                  <p className="text-red-500 text-sm mt-1">{errors.name}</p>
                )}
              </div>
              <div>
                <label className="block font-medium mb-1">
                  Mobile Number <span className="text-red-500">*</span>
                </label>
                <input
                  type="text"
                  name="mobileNumber"
                  value={formData.mobileNumber}
                  onChange={handleChange}
                  maxLength="10"
                  className="border border-gray-300 p-2 w-full rounded focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                  disabled={submitting}
                />
                {errors.mobileNumber && (
                  <p className="text-red-500 text-sm mt-1">{errors.mobileNumber}</p>
                )}
              </div>
              <div>
                <label className="block font-medium mb-1">
                  Address <span className="text-red-500">*</span>
                </label>
                <textarea
                  name="address"
                  value={formData.address}
                  onChange={handleChange}
                  className="border border-gray-300 p-2 w-full rounded focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                  rows="3"
                  disabled={submitting}
                />
                {errors.address && (
                  <p className="text-red-500 text-sm mt-1">{errors.address}</p>
                )}
              </div>
              <div className="flex justify-end gap-2 pt-2">
                <button
                  type="button"
                  onClick={closeModal}
                  className="px-4 py-2 border border-gray-300 rounded hover:bg-gray-50 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
                  disabled={submitting}
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  className="px-4 py-2 bg-blue-600 text-white rounded hover:bg-blue-700 transition-colors disabled:bg-blue-400 disabled:cursor-not-allowed flex items-center gap-2"
                  disabled={submitting}
                >
                  {submitting && (
                    <svg className="animate-spin h-4 w-4 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                      <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4"></circle>
                      <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                    </svg>
                  )}
                  {submitting ? "Saving..." : "Save"}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Delete Modal */}
      {modalType === "delete" && selectedAgents.length > 0 && (
        <div
          className="fixed inset-0 bg-opacity-50 flex justify-center items-center z-50 p-4"
           style={{ background: "rgba(1, 1, 1, 0.52)" }}
          onClick={(e) => {
            if (e.target === e.currentTarget && !deleting) closeModal();
          }}
        >
          <div className="bg-white rounded-lg p-6 w-full max-w-md shadow-xl">
            <h2 className="text-lg font-semibold mb-2 text-red-600 flex items-center gap-2">
              <i className="fa-solid fa-triangle-exclamation"></i>
              Confirm Delete
            </h2>
            {selectedAgents.length === 1 ? (
              <>
                <p className="mb-2 text-gray-700">
                  Type <strong className="text-red-600">{selectedAgents[0].name}</strong> to confirm deletion.
                </p>
                <input
                  type="text"
                  value={deleteConfirmText}
                  onChange={(e) => setDeleteConfirmText(e.target.value)}
                  className="border border-gray-300 p-2 w-full rounded mb-4 focus:ring-2 focus:ring-red-500 focus:border-transparent"
                  disabled={deleting}
                  placeholder="Type agent name"
                  autoFocus
                />
              </>
            ) : (
              <p className="mb-4 text-gray-700">
                You are about to delete{" "}
                <strong className="text-red-600">{selectedAgents.length}</strong> agents.
                This action cannot be undone.
              </p>
            )}
            <div className="flex justify-end gap-2">
              <button
                onClick={closeModal}
                className="px-4 py-2 border border-gray-300 rounded hover:bg-gray-50 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
                disabled={deleting}
              >
                Cancel
              </button>
              <button
                onClick={confirmDelete}
                disabled={
                  deleting ||
                  (selectedAgents.length === 1 &&
                    deleteConfirmText !== selectedAgents[0].name)
                }
                className={`px-4 py-2 rounded text-white transition-colors flex items-center gap-2 ${
                  selectedAgents.length === 1 &&
                  deleteConfirmText !== selectedAgents[0].name
                    ? "bg-gray-300 cursor-not-allowed"
                    : "bg-red-600 hover:bg-red-700 disabled:bg-red-400 disabled:cursor-not-allowed"
                }`}
              >
                {deleting && (
                  <svg className="animate-spin h-4 w-4 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                    <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4"></circle>
                    <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                  </svg>
                )}
                {deleting ? "Deleting..." : "Delete"}
              </button>
            </div>
          </div>
        </div>
      )}

      <ToastContainer
        position="top-right"
        autoClose={3000}
        hideProgressBar={false}
        newestOnTop={false}
        closeOnClick
        pauseOnFocusLoss
        draggable
        pauseOnHover
        theme="light"
      />
    </div>
  );
}
