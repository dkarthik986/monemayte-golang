"use client";

import { useEffect, useState } from "react";
import JWTToken from "@/hooks/useJwtToken";
import { ToastContainer, toast } from "react-toastify";
import useUser from "@/hooks/useUser";

export default function BranchList() {
  const jwtToken = JWTToken();
  const userContext = useUser();
  const user = userContext?.user?.user;

  const [branches, setBranches] = useState([]);
  const [branchHeads, setBranchHeads] = useState([]);
  const [selectedBranch, setSelectedBranch] = useState(null);

  const [modalType, setModalType] = useState(null); 
  const [organizationId, setOrganizationId] = useState(null);  

  if (!user) return <></>; 
  
  const [formData, setFormData] = useState({
    name: "",
    address: "",
    mobileNumber: "",
    phoneNumber: "",
    email: "",
    organizationId: "",
    branchHeadIds: [],
  });

  // ---------------------------------
  // FETCH LIST
  // ---------------------------------
  const fetchBranches = async () => {
    try {
      const res = await fetch(
        `/api/common/get?targetUrl=${encodeURIComponent(
          `/api/branches/organization/${organizationId}`,
        )}`,
        {
          headers: { Authorization: jwtToken },
        },
      );

      const data = await res.json();
      setBranches(data);
    } catch {
      toast.error("Failed to fetch branches");
    }
  };

  // ---------------------------------
  // FETCH HEADS
  // ---------------------------------
  const fetchHeads = async () => {
    const res = await fetch(
      `/api/common/get?targetUrl=${encodeURIComponent("/api/users/getAll")}`,
      {
        headers: { Authorization: jwtToken },
      },
    );

    const data = await res.json();
    setBranchHeads(Array.isArray(data) ? data : []);
  };

  useEffect(() => {
    if (user?.orgId) {
      setOrganizationId(user.orgId);
      setFormData((prev) => ({ ...prev, organizationId: user.orgId }));
    }
  }, [user]);

  useEffect(() => {
    if (jwtToken && organizationId) {
      fetchBranches();
      fetchHeads();
    }
  }, [jwtToken, organizationId]);

  // ---------------------------------
  // HANDLERS
  // ---------------------------------
  const handleChange = (e) =>
    setFormData({ ...formData, [e.target.name]: e.target.value });

  const handleMultiSelect = (e) => {
    const values = Array.from(e.target.selectedOptions, (o) => Number(o.value));

    setFormData({ ...formData, branchHeadIds: values });
  };

  const openAdd = () => {
    setModalType("add");
    setSelectedBranch(null);
    resetForm();
  };

  const openEdit = (branch) => {
    setModalType("edit");
    setSelectedBranch(branch);

    setFormData({
      ...branch,
      branchHeadIds: branch.branchHeadIds || [],
    });
  };

  const resetForm = () => {
    setFormData({
      name: "",
      address: "",
      mobileNumber: "",
      phoneNumber: "",
      email: "",
      organizationId: organizationId || "",
      branchHeadIds: [],
    });
  };

  // ---------------------------------
  // SUBMIT
  // ---------------------------------
  const handleSubmit = async (e) => {
    e.preventDefault();

    try {
      let response;

      // ADD
      if (modalType === "add") {
        response = await fetch(
          `/api/common/post?targetUrl=${encodeURIComponent(`/api/branches`)}`,
          {
            method: "POST",
            headers: {
              "Content-Type": "application/json",
              Authorization: jwtToken,
            },
            body: JSON.stringify(formData),
          },
        );
      }

      // EDIT
      if (modalType === "edit") {
        response = await fetch(
          `/api/common/put?targetUrl=${encodeURIComponent(
            `/api/branches/${selectedBranch.id}`,
          )}`,
          {
            method: "PUT",
            headers: {
              "Content-Type": "application/json",
              Authorization: jwtToken,
            },
            body: JSON.stringify(formData),
          },
        );

        // update heads separately
        await fetch(
          `/api/common/patch?targetUrl=${encodeURIComponent(
            `/api/branches/${selectedBranch.id}/heads`,
          )}`,
          {
            method: "PATCH",
            headers: {
              "Content-Type": "application/json",
              Authorization: jwtToken,
            },
            body: JSON.stringify(formData.branchHeadIds),
          },
        );
      }

      if (response.ok) {
        toast.success("Saved successfully");
        fetchBranches();
        setModalType(null);
      }
    } catch {
      toast.error("Save failed");
    }
  };

  // ---------------------------------
  // UI
  // ---------------------------------
  return (
    <div className="p-6 bg-white">
      <h1 className="text-xl font-semibold mb-4">Branch List</h1>

      <button
        onClick={openAdd}
        className="bg-blue-600 text-white px-4 py-2 rounded mb-4"
      >
        + Add Branch
      </button>

      <table className="w-full border">
        <thead className="bg-gray-100">
          <tr>
            <th className="border p-2">Name</th>
            <th className="border p-2">Mobile</th>
            <th className="border p-2">Email</th>
            <th className="border p-2">Actions</th>
          </tr>
        </thead>
        <tbody>
          {branches?.content?.map((b) => (
            <tr key={b.id}>
              <td className="border p-2">{b.name}</td>
              <td className="border p-2">{b.mobileNumber}</td>
              <td className="border p-2">{b.email}</td>
              <td className="border p-2">
                <button onClick={() => openEdit(b)} className="text-blue-600">
                  Edit
                </button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>

      {/* MODAL */}
      {(modalType === "add" || modalType === "edit") && (
        <div className="fixed inset-0 bg-black/40 flex items-center justify-center">
          <div className="bg-white p-6 rounded w-96">
            <form onSubmit={handleSubmit} className="space-y-3">
              <input
                name="name"
                value={formData.name}
                onChange={handleChange}
                placeholder="Name"
                className="input"
              />
              <input
                name="mobileNumber"
                value={formData.mobileNumber}
                onChange={handleChange}
                placeholder="Mobile"
                className="input"
              />
              <input
                name="email"
                value={formData.email}
                onChange={handleChange}
                placeholder="Email"
                className="input"
              />

              {/* Multi select */}
              <select
                multiple
                value={formData.branchHeadIds}
                onChange={handleMultiSelect}
                className="border w-full h-28 rounded"
              >
                {branchHeads.map((h) => (
                  <option key={h.id} value={h.id}>
                    {h.fullName || h.name}
                  </option>
                ))}
              </select>

              <button className="bg-blue-600 text-white w-full py-2 rounded">
                Save
              </button>
            </form>
          </div>
        </div>
      )}

      <ToastContainer />
    </div>
  );
}
