"use client";

import { useEffect, useMemo, useState } from "react";
import JWTToken from "@/hooks/useJwtToken";
import { ToastContainer, toast } from "react-toastify";

const ROLE_OPTIONS = [
  { id: 1, label: "Admin" },
  { id: 2, label: "ORG_ADMIN" },
  { id: 3, label: "BRANCH_ADMIN" },
  { id: 4, label: "OPERATOR" },
  { id: 5, label: "COL_AGENT" },
];

const initialForm = {
  fullName: "",
  email: "",
  mobileNumber: "",
  address: "",
  roleId: "",
  organizationId: "",
  branchId: "",
};

export default function UserListPage() {
  const jwtToken = JWTToken();
  const [users, setUsers] = useState([]);
  const [organizations, setOrganizations] = useState([]);
  const [branches, setBranches] = useState([]);
  const [showAddForm, setShowAddForm] = useState(false);
  const [searchTerm, setSearchTerm] = useState("");
  const [formData, setFormData] = useState(initialForm);
  const [loadingUsers, setLoadingUsers] = useState(false);
  const [savingUser, setSavingUser] = useState(false);

  const fetchUsers = async () => {
    try {
      setLoadingUsers(true);
      const response = await fetch(
        `/api/common/get?targetUrl=${encodeURIComponent("/api/users/getAll")}`,
        {
          method: "GET",
          headers: {
            "Content-Type": "application/json",
            Authorization: jwtToken,
          },
        }
      );

      const result = await response.json();
      if (!response.ok) {
        toast.error(result.error || "Failed to load users.");
        return;
      }

      setUsers(Array.isArray(result) ? result : []);
    } catch (error) {
      toast.error(error.message || "Failed to load users.");
    } finally {
      setLoadingUsers(false);
    }
  };

  const fetchOrganizations = async () => {
    try {
      const response = await fetch(
        `/api/common/get?targetUrl=${encodeURIComponent(
          "/api/organizations/getAll"
        )}`,
        {
          method: "GET",
          headers: {
            "Content-Type": "application/json",
            Authorization: jwtToken,
          },
        }
      );

      const result = await response.json();
      if (!response.ok) {
        toast.error(result.error || "Failed to load organizations.");
        return;
      }

      setOrganizations(Array.isArray(result) ? result : []);
    } catch (error) {
      toast.error(error.message || "Failed to load organizations.");
    }
  };

  const fetchBranches = async (organizationId) => {
    if (!organizationId) {
      setBranches([]);
      return;
    }

    try {
      const response = await fetch(
        `/api/common/get?targetUrl=${encodeURIComponent(
          `/api/branches/organization/${organizationId}?page=0&size=100`
        )}`,
        {
          method: "GET",
          headers: {
            "Content-Type": "application/json",
            Authorization: jwtToken,
          },
        }
      );

      const result = await response.json();
      if (!response.ok) {
        toast.error(result.error || "Failed to load branches.");
        return;
      }

      setBranches(Array.isArray(result.content) ? result.content : []);
    } catch (error) {
      toast.error(error.message || "Failed to load branches.");
    }
  };

  useEffect(() => {
    if (jwtToken) {
      fetchUsers();
      fetchOrganizations();
    }
  }, [jwtToken]);

  useEffect(() => {
    if (jwtToken && formData.organizationId) {
      fetchBranches(formData.organizationId);
    } else {
      setBranches([]);
    }
  }, [jwtToken, formData.organizationId]);

  const filteredUsers = useMemo(() => {
    const term = searchTerm.trim().toLowerCase();
    if (!term) return users;

    return users.filter((user) =>
      [
        user.fullName,
        user.email,
        user.mobileNumber,
        user.address,
        user.roleId,
        user.organizationId,
        user.branchId,
      ]
        .filter(Boolean)
        .some((value) => String(value).toLowerCase().includes(term))
    );
  }, [users, searchTerm]);

  const handleChange = (e) => {
    const { name, value } = e.target;

    if (name === "organizationId") {
      setFormData((prev) => ({
        ...prev,
        organizationId: value,
        branchId: "",
      }));
      return;
    }

    setFormData((prev) => ({
      ...prev,
      [name]: value,
    }));
  };

  const handleSubmit = async (e) => {
    e.preventDefault();

    try {
      setSavingUser(true);

      const payload = {
        fullName: formData.fullName,
        email: formData.email,
        mobileNumber: formData.mobileNumber,
        address: formData.address,
        roleId: Number(formData.roleId),
        organizationId: Number(formData.organizationId),
        branchId: Number(formData.branchId),
      };

      const response = await fetch(
        `/api/common/post?targetUrl=${encodeURIComponent(
          "/api/users?createdBy=1"
        )}`,
        {
          method: "POST",
          headers: {
            "Content-Type": "application/json",
            Authorization: jwtToken,
          },
          body: JSON.stringify(payload),
        }
      );

      const result = await response.json();
      if (!response.ok) {
        toast.error(result.error || "Failed to add user.");
        return;
      }

      toast.success("User added successfully.");
      setFormData(initialForm);
      setBranches([]);
      setShowAddForm(false);
      fetchUsers();
    } catch (error) {
      toast.error(error.message || "Failed to add user.");
    } finally {
      setSavingUser(false);
    }
  };

  return (
    <div className="min-h-screen bg-white p-6">
      <div className="mx-auto max-w-6xl">
        <div className="mb-6">
          <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
            <div>
              <h1 className="text-2xl font-bold text-gray-900">Users</h1>
              <p className="mt-1 text-sm text-gray-500">
                View users and add a new user.
              </p>
            </div>

            <button
              type="button"
              onClick={() => setShowAddForm(true)}
              className="rounded-md bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700"
            >
              Add User
            </button>
          </div>
        </div>

        <div className="rounded-xl border border-gray-200 bg-white shadow-sm">
            <div className="border-b border-gray-200 p-5">
              <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
                <div>
                  <h2 className="text-lg font-semibold text-gray-800">
                    User List
                  </h2>
                  <p className="mt-1 text-sm text-gray-500">
                    {loadingUsers
                      ? "Loading users..."
                      : `${filteredUsers.length} user${
                          filteredUsers.length === 1 ? "" : "s"
                        } found`}
                  </p>
                </div>

                <input
                  type="text"
                  value={searchTerm}
                  onChange={(e) => setSearchTerm(e.target.value)}
                  placeholder="Search users"
                  className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm outline-none focus:border-blue-500 sm:w-64"
                />
              </div>
            </div>

            <div className="overflow-x-auto">
              <table className="min-w-full text-sm">
                <thead className="bg-gray-50">
                  <tr>
                    <HeadCell>Name</HeadCell>
                    <HeadCell>Email</HeadCell>
                    <HeadCell>Mobile</HeadCell>
                    <HeadCell>Role</HeadCell>
                    <HeadCell>Organization</HeadCell>
                    <HeadCell>Branch</HeadCell>
                  </tr>
                </thead>
                <tbody>
                  {filteredUsers.length > 0 ? (
                    filteredUsers.map((user) => (
                      <tr key={user.id} className="border-t border-gray-100">
                        <BodyCell>{user.fullName || "-"}</BodyCell>
                        <BodyCell>{user.email || "-"}</BodyCell>
                        <BodyCell>{user.mobileNumber || "-"}</BodyCell>
                        <BodyCell>{findRoleLabel(user.roleId)}</BodyCell>
                        <BodyCell>{user.organizationId || "-"}</BodyCell>
                        <BodyCell>{user.branchId || "-"}</BodyCell>
                      </tr>
                    ))
                  ) : (
                    <tr>
                      <td
                        colSpan="6"
                        className="px-4 py-10 text-center text-gray-500"
                      >
                        {loadingUsers ? "Loading..." : "No users found"}
                      </td>
                    </tr>
                  )}
                </tbody>
              </table>
            </div>
          </div>
        {showAddForm && (
          <div className="fixed inset-0 z-50 overflow-y-auto bg-black/40 p-4">
            <div className="flex min-h-full items-center justify-center py-6">
              <div className="w-full max-w-lg rounded-xl bg-white p-5 shadow-xl max-h-[90vh] overflow-y-auto">
              <div className="mb-4 flex items-center justify-between">
                <h2 className="text-lg font-semibold text-gray-800">Add User</h2>
                <button
                  type="button"
                  onClick={() => {
                    setShowAddForm(false);
                    setFormData(initialForm);
                    setBranches([]);
                  }}
                  className="rounded-md px-3 py-1 text-sm text-gray-500 hover:bg-gray-100"
                >
                  Close
                </button>
              </div>

              <form onSubmit={handleSubmit} className="space-y-4">
                <Field label="Full Name">
                  <input
                    name="fullName"
                    value={formData.fullName}
                    onChange={handleChange}
                    required
                    className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm outline-none focus:border-blue-500"
                  />
                </Field>

                <Field label="Email">
                  <input
                    type="email"
                    name="email"
                    value={formData.email}
                    onChange={handleChange}
                    required
                    className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm outline-none focus:border-blue-500"
                  />
                </Field>

                <Field label="Mobile Number">
                  <input
                    name="mobileNumber"
                    value={formData.mobileNumber}
                    onChange={handleChange}
                    required
                    className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm outline-none focus:border-blue-500"
                  />
                </Field>

                <Field label="Address">
                  <textarea
                    name="address"
                    value={formData.address}
                    onChange={handleChange}
                    rows={3}
                    required
                    className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm outline-none focus:border-blue-500"
                  />
                </Field>

                <Field label="Role">
                  <select
                    name="roleId"
                    value={formData.roleId}
                    onChange={handleChange}
                    required
                    className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm outline-none focus:border-blue-500"
                  >
                    <option value="">Select Role</option>
                    {ROLE_OPTIONS.map((role) => (
                      <option key={role.id} value={role.id}>
                        {role.label}
                      </option>
                    ))}
                  </select>
                </Field>

                <Field label="Organization">
                  <select
                    name="organizationId"
                    value={formData.organizationId}
                    onChange={handleChange}
                    required
                    className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm outline-none focus:border-blue-500"
                  >
                    <option value="">Select Organization</option>
                    {organizations.map((org) => (
                      <option key={org.id} value={org.id}>
                        {org.name}
                      </option>
                    ))}
                  </select>
                </Field>

                <Field label="Branch">
                  <select
                    name="branchId"
                    value={formData.branchId}
                    onChange={handleChange}
                    required
                    disabled={!formData.organizationId}
                    className="w-full rounded-md border border-gray-300 px-3 py-2 text-sm outline-none focus:border-blue-500 disabled:bg-gray-100"
                  >
                    <option value="">Select Branch</option>
                    {branches.map((branch) => (
                      <option key={branch.id} value={branch.id}>
                        {branch.name}
                      </option>
                    ))}
                  </select>
                </Field>

                <button
                  type="submit"
                  disabled={savingUser || !jwtToken}
                  className="w-full rounded-md bg-blue-600 px-4 py-2 text-sm font-medium text-white hover:bg-blue-700 disabled:cursor-not-allowed disabled:bg-blue-300"
                >
                  {savingUser ? "Saving..." : "Add User"}
                </button>
              </form>
            </div>
          </div>
          </div>
        )}
      </div>

      <ToastContainer position="top-right" autoClose={3000} theme="light" />
    </div>
  );
}

function Field({ label, children }) {
  return (
    <label className="block">
      <span className="mb-1 block text-sm font-medium text-gray-700">
        {label}
      </span>
      {children}
    </label>
  );
}

function HeadCell({ children }) {
  return (
    <th className="px-4 py-3 text-left text-xs font-semibold uppercase tracking-wide text-gray-500">
      {children}
    </th>
  );
}

function BodyCell({ children }) {
  return <td className="px-4 py-3 text-gray-700">{children}</td>;
}

function findRoleLabel(roleId) {
  return ROLE_OPTIONS.find((role) => role.id === roleId)?.label || roleId || "-";
}
