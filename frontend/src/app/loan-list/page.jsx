"use client";

import { useState, useEffect, useRef } from "react";
import Link from "next/link";
import JWTToken from "@/hooks/useJwtToken";
import AddLoan from "@/components/loan/AddLoan";

import { ToastContainer, toast } from "react-toastify";
import { jwtDecode } from "jwt-decode";
import Pagination from "@/components/Pagination";

export default function LoanManager() {
  const jwtToken = JWTToken();
  const [loans, setLoans] = useState([]);
  const [closedloans, setClosedLoans] = useState([]);
  const [activeTab, setActiveTab] = useState("loans"); // 'loans' | 'closed'
  const [page, setPage] = useState(1);
  const [size, setSize] = useState(25);
  const [activeRecords, setActiveRecords] = useState(0);
  const [closedRecords, setClosedRecords] = useState(0);

  const [selectedLoans, setSelectedLoans] = useState([]);
  const [loading, setLoading] = useState(false);
  const [showForm, setShowForm] = useState(false);
  const [editLoan, setEditLoan] = useState(null);
  const [showDeleteModal, setShowDeleteModal] = useState(false);
  const [deleteConfirmName, setDeleteConfirmName] = useState("");
  const [loanAmount, setLoanAmount] = useState(0);
  const [interestPerMonth, setInterestPerMonth] = useState(0);
  const [loanInstallments, setLoanInstallments] = useState(0);
  const [loandocumentcharges, setLoandocumentcharges] = useState(0);
  const [commissioncharges, setCommissioncharges] = useState(0);
  const [overduePercentage, setOverduePercentage] = useState(0);
  const [penaltyFixedAmount, setPenaltyFixedAmount] = useState(0);

  const [dueAmount, setDueAmount] = useState(0);
  const [selectedOption, setSelectedOption] = useState({
    value: "direct_customer",
    label: "Direct customer",
  });
  const [searchTerm, setSearchTerm] = useState("");

  // ✅ Fetch all loans
  const [referredById, setReferredById] = useState(null);
  const [branchId, setBranchId] = useState(null);
  const [organizationId, setOrganizationId] = useState(null);
  useEffect(() => {
    try {
      if (jwtToken) {
        const decoded = jwtDecode(jwtToken);
        setBranchId(decoded?.branchId);
        setOrganizationId(decoded?.orgId);
      }
    } catch (err) {
      console.error("Invalid token", err);
    }
  }, [jwtToken]);
  const fetchAllLoans = async () => {
    try {
      setLoading(true);
      const response = await fetch(
        `/api/common/get?targetUrl=${encodeURIComponent(
          `/api/loans/list?branchId=${branchId}&organization=${organizationId}&page=${page}&size=${size}`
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
      if (response.ok) {
        setLoans(result.content || []);
        setActiveRecords(result.totalElements || 0);
      } else {
        toast.error(result.error || "Something went wrong, try again.");
      }
    } catch (err) {
      toast.error(err || "Something went wrong, try again.");
    } finally {
      setLoading(false);
    }
  };
  const fetchClosedLoans = async () => {
    try {
      setLoading(true);
      const response = await fetch(
        `/api/common/get?targetUrl=${encodeURIComponent(
          `/api/loans/closedList?branchId=${branchId}&organization=${organizationId}&page=${page}&size=${size}`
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
      if (response.ok) {
        setClosedLoans(result.content || []);
        setClosedRecords(result.totalElements || 0);
      } else {
        toast.error(result.error || "Something went wrong, try again.");
      }
    } catch (err) {
      toast.error(err || "Something went wrong, try again.");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (!jwtToken || !branchId || !organizationId) return;

    if (activeTab === "loans") {
      fetchAllLoans();
    } else {
      fetchClosedLoans();
    }
  }, [jwtToken, branchId, organizationId, page, size, activeTab]);

  const handleCheckboxChange = (id) => {
    if (selectedLoans.includes(id)) {
      setSelectedLoans(selectedLoans.filter((item) => item !== id));
    } else {
      setSelectedLoans([...selectedLoans, id]);
    }
  };

  const handleDelete = () => {
    setShowDeleteModal(true);
  };

  const confirmDelete = async () => {
    const loan = loans.find((item) => item.loanId === selectedLoans[0]);
    if (!loan) {
      toast.error("Selected loan was not found.");
      return;
    }

    if ((loan.borrowerName || "").trim() !== deleteConfirmName.trim()) {
      toast.error("Borrower name does not match. Cannot delete.");
      return;
    }

    try {
      setLoading(true);
      let lastResult = null;

      for (const loanId of selectedLoans) {
        const response = await fetch(
          `/api/common/delete?targetUrl=${encodeURIComponent(
            `/api/loans/delete/${loanId}`
          )}`,
          {
            method: "DELETE",
            headers: {
              "Content-Type": "application/json",
              Authorization: jwtToken,
            },
          }
        );

        const result = await response.json();
        if (!response.ok) {
          toast.error(result.error || "Failed to delete loan.");
          return;
        }

        lastResult = result;
      }

      toast.success(lastResult?.message || "Loan deleted successfully!");
      setSelectedLoans([]);
      setShowDeleteModal(false);
      setDeleteConfirmName("");
      if (activeTab === "loans") {
        fetchAllLoans();
      } else {
        fetchClosedLoans();
      }
    } catch (err) {
      toast.error(err?.message || "Something went wrong, try again.");
    } finally {
      setLoading(false);
    }
  };

  // ✅ Submit form (Add/Edit Loan)
  const handleFormSubmit = async (e) => {
    e.preventDefault();
    const form = new FormData(e.target);

    const payload = {
      borrower: {
        name: form.get("borrowerName"),
        primaryMobile: form.get("borrowerMobile"),
        secondaryMobile: form.get("borrowerMobile2") || "",
        address: form.get("borrowerAddress"),
        photo: form.get("borrowerPhoto")?.name || "",
        idProof: form.get("borrowerAadhaar") || "",
      },
      guarantor: {
        name: form.get("guarantorName"),
        mobile: form.get("guarantorMobile"),
        secondaryMobile: form.get("guarantorMobile2") || "",
        address: form.get("guarantorAddress"),
        photo: form.get("guarantorPhoto")?.name || "",
        idProof: form.get("guarantorAadhaar") || "",
      },
      vehicle: {
        vehicleNumber: form.get("vehicleNumber"),
        makeModel: form.get("vehicleModel"),
        chassisNumber: form.get("chassisNumber"),
        engineNumber: form.get("engineNumber"),
        policeFine: form.get("policeFine"),
      },
      loanAmount: Number(loanAmount),
      interestPerMonth: Number(interestPerMonth),
      interestRate: Number(interestPerMonth) * 12 || 0,
      interestType: "FLAT",
      numberOfInstallments: Number(loanInstallments),
      installmentDueDate: form.get("loanStartDate"),
      referredByType: selectedOption?.value?.toUpperCase(),
      referredById: referredById,

      commission: Number(commissioncharges) || 0,
      overduePercentage: Number(overduePercentage) || 0,
      penaltyFixedAmount: Number(penaltyFixedAmount) || 0,
      documentCharges: Number(loandocumentcharges) || 0,
      branchId: Number(branchId),
      orgId: Number(organizationId),
      loanRecipit: "",
    };

    try {
      const response = await fetch(
        `/api/common/post?targetUrl=${encodeURIComponent(
          editLoan
            ? `/api/loans/update/${editLoan.loanId}`
            : `/api/loans/create`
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
      if (response.ok) {
        toast.success(result.message || "Loan added successfully!");
        fetchAllLoans();
      } else {
        toast.error(result.error || "Something went wrong, try again.");
        return;
      }

      setShowForm(false);
      setLoanAmount(0);
      setInterestPerMonth(0);
      setLoanInstallments(0);
      setDueAmount(0);
      setOverduePercentage(0);
      setPenaltyFixedAmount(0);
    } catch (err) {
      toast.error(err || "Something went wrong, try again.");
    }
  };

  return (
    <div className="min-h-screen p-6 bg-white">
      <h1 className="text-2xl font-bold mb-4">Loan List</h1>
      <div className="flex justify-between mb-4">
        <input
          type="text"
          placeholder="Search by HP number, name, or mobile number"
          value={searchTerm}
          onChange={(e) => {
            setSearchTerm(e.target.value.toLowerCase());
            setPage(1);
          }}
          className="border border-gray-300 px-3 py-2 rounded w-1/3"
        />

        <div className="flex items-center gap-2">
          {selectedLoans.length > 0 && (
            <div className="relative">
              <button className="bg-gray-200 px-3 py-1 rounded">
                Actions <i className="fa-solid fa-caret-down ml-1" />
              </button>
              <div className="absolute bg-white shadow border border-gray-300 mt-1 right-0 w-32 z-10">
                <button
                  className="w-full text-left px-3 py-2 hover:bg-gray-100"
                  onClick={handleDelete}
                >
                  <i className="fa-solid fa-trash text-xs me-1 text-red-500 "></i>{" "}
                  Delete
                </button>
              </div>
            </div>
          )}

          <button
            onClick={() => setShowForm(true)}
            className="bg-blue-600 text-white px-4 py-2 rounded"
          >
            <i className="fa-solid fa-plus me-1" /> Add Loan
          </button>
        </div>
      </div>

      {/* Loan Table */}

      <div className="flex border-b border-gray-200 mb-2">
        <button
          onClick={() => {
            setActiveTab("loans");
            setPage(1);
          }}
          className={`px-4 py-2 ${
            activeTab === "loans"
              ? "border-b-2 border-blue-600 font-semibold text-blue-500"
              : "border rounded-xs border-gray-200 text-gray-400 border-b-0"
          }`}
        >
          Active Loans
        </button>

        <button
          onClick={() => {
            setActiveTab("closed");
            setPage(1);
          }}
          className={`px-4 py-2 ${
            activeTab === "closed"
              ? "border-b-2 border-blue-600 font-semibold text-blue-500"
              : "border rounded-xs border-gray-200 text-gray-400 border-b-0"
          }`}
        >
          Closed Loans
        </button>
      </div>

      {activeTab === "loans" && (
        <table className="min-w-full bg-white border border-gray-200 rounded listtable text-sm">
          <thead className="bg-gray-100">
            <tr>
              <th className="p-1 border">Select</th>
              {/* <th className="p-1 border text-right">ID</th> */}
              <th className="p-1 border text-right">HP Number</th>

              <th className="p-1 border">Borrower</th>
              <th className="p-1 border">Mobile</th>
              <th className="p-1 border">Guarantor</th>
              <th className="p-1 border">Guarantor Mobile</th>
              <th className="p-1 border">Loan Amount</th>
              <th className="p-1 border">No of Inst</th>
              <th className="p-1 border">Start Date</th>
              <th className="p-1 border">Vechicle Number</th>
              <th className="p-1 border">Overdue 30 days</th>
              <th className="p-1 border">Loan Status</th>
            </tr>
          </thead>
          <tbody>
            {loans.length > 0 ? (
              (() => {
                const filteredLoans = loans.filter((loan) => {
                  if (!searchTerm) return true; // no filter applied
                  const hp = loan?.hpNumber?.toLowerCase() || "";
                  const name = loan?.borrowerName?.toLowerCase() || "";
                  const mobile = loan?.borrowerMobile?.toLowerCase() || "";
                  return (
                    hp.includes(searchTerm) ||
                    name.includes(searchTerm) ||
                    mobile.includes(searchTerm)
                  );
                });

                // 🧠 If search is active but no results found
                if (filteredLoans.length === 0 && searchTerm) {
                  return (
                    <tr>
                      <td
                        colSpan="12"
                        className="p-4 text-center text-gray-500"
                      >
                        No data found as per your search
                      </td>
                    </tr>
                  );
                }

                // 🧠 Otherwise, render filtered rows
                return filteredLoans.map((loan) => (
                  <tr key={loan.loanId}>
                    <td className="p-1 border text-center">
                      <input
                        type="checkbox"
                        checked={selectedLoans.includes(loan.loanId)}
                        onChange={() => handleCheckboxChange(loan.loanId)}
                      />
                    </td>
                    <td className="p-1 border text-blue-400 text-right">
                      <Link href={`/loan/${loan.loanId}`}>{loan.hpNumber}</Link>
                    </td>
                    <td className="p-1 border">{loan?.borrowerName}</td>
                    <td className="p-1 border">{loan?.borrowerMobile}</td>
                    <td className="p-1 border">{loan?.guarantorName}</td>
                    <td className="p-1 border">{loan?.guarantorMobile}</td>
                    <td className="p-1 border text-right">
                      <i className="fa-solid fa-indian-rupee-sign"></i>{" "}
                      {loan.loanAmount?.toLocaleString("en-IN")}
                    </td>
                    <td className="p-1 border text-right">
                      {loan.numberOfInstallments}
                    </td>
                    <td className="p-1 border">
                      {loan.installmentStartDate
                        ? new Date(
                            loan.installmentStartDate
                          ).toLocaleDateString("en-GB", {
                            day: "2-digit",
                            month: "short",
                            year: "numeric",
                          })
                        : ""}
                    </td>
                    <td className="p-1 border">{loan.vehicleNumber}</td>
                    <td className="p-1 border">
                      {loan.overdue30Days ? (
                        <span className="text-red-500">Yes</span>
                      ) : (
                        "No"
                      )}
                    </td>
                    <td className="p-1 border">{loan?.loanStatus}</td>
                  </tr>
                ));
              })()
            ) : (
              <tr>
                <td colSpan="12" className="p-4 text-center text-gray-500">
                  No loans found
                </td>
              </tr>
            )}
          </tbody>
        </table>
      )}

      {/* CLOSED LOANS TABLE */}
      {activeTab === "closed" && (
        <table className="min-w-full bg-white border border-gray-200 rounded listtable text-sm">
          <thead className="bg-gray-100">
            <tr>
              <th className="p-1 border text-right">HP Number</th>
              <th className="p-1 border">Borrower</th>
              <th className="p-1 border">Mobile</th>
              <th className="p-1 border">Guarantor</th>
              <th className="p-1 border">Guarantor Mobile</th>
              <th className="p-1 border">Loan Amount</th>
              <th className="p-1 border">No of Inst</th>
              <th className="p-1 border">Start Date</th>
              <th className="p-1 border">Vechicle Number</th>
              <th className="p-1 border">Overdue 30 days</th>
              <th className="p-1 border">Loan Status</th>
            </tr>
          </thead>
          <tbody>
            {closedloans.length > 0 ? (
              closedloans.map((loan) => (
                <tr key={loan.loanId}>
                  <td className="p-1 border text-blue-400 text-right">
                    <Link target="_blank" href={`/loan/${loan.loanId}`}>{loan.hpNumber}</Link>
                  </td>
                  <td className="p-1 border">{loan.borrowerName}</td>
                  <td className="p-1 border">{loan.borrowerMobile}</td>
                  <td className="p-1 border">{loan.guarantorName}</td>
                  <td className="p-1 border">{loan.guarantorMobile}</td>
                  <td className="p-1 border text-right">
                    <i className="fa-solid fa-indian-rupee-sign"></i>{" "}
                    {loan.loanAmount?.toLocaleString("en-IN")}
                  </td>
                  <td className="p-1 border text-right">
                    {loan.numberOfInstallments}
                  </td>
                  <td className="p-1 border">
                    {loan.installmentStartDate
                      ? new Date(loan.installmentStartDate).toLocaleDateString(
                          "en-GB",
                          {
                            day: "2-digit",
                            month: "short",
                            year: "numeric",
                          }
                        )
                      : ""}
                  </td>
                  <td className="p-1 border">{loan.vehicleNumber}</td>
                  <td className="p-1 border">
                    {loan.overdue30Days ? (
                      <span className="text-red-500">Yes</span>
                    ) : (
                      "No"
                    )}
                  </td>
                  <td className="p-1 border">{loan?.loanStatus}</td>
                </tr>
              ))
            ) : (
              <tr>
                <td colSpan="10" className="p-4 text-center text-gray-500">
                  No closed loans found
                </td>
              </tr>
            )}
          </tbody>
        </table>
      )}
      {activeTab === "loans" && activeRecords > size && (
        <Pagination
          page={page}
          size={size}
          total={activeRecords}
          onPageChange={setPage}
          onSizeChange={(newSize) => {
            setSize(newSize);
            setPage(1);
          }}
        />
      )}

      {activeTab === "closed" && closedRecords > size && (
        <Pagination
          page={page}
          size={size}
          total={closedRecords}
          onPageChange={setPage}
          onSizeChange={(newSize) => {
            setSize(newSize);
            setPage(1);
          }}
        />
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
      {/* Add/Edit Loan Modal */}
      {showForm && (
        <AddLoan
          handleFormSubmit={handleFormSubmit}
          editLoan={editLoan}
          selectedOption={selectedOption}
          setSelectedOption={setSelectedOption}
          loanAmount={loanAmount}
          setLoanAmount={setLoanAmount}
          interestPerMonth={interestPerMonth}
          setInterestPerMonth={setInterestPerMonth}
          loanInstallments={loanInstallments}
          setLoanInstallments={setLoanInstallments}
          loandocumentcharges={loandocumentcharges}
          setLoandocumentcharges={setLoandocumentcharges}
          commissioncharges={commissioncharges}
          setCommissioncharges={setCommissioncharges}
          overduePercentage={overduePercentage}
          setOverduePercentage={setOverduePercentage}
          penaltyFixedAmount={penaltyFixedAmount}
          setPenaltyFixedAmount={setPenaltyFixedAmount}
          dueAmount={dueAmount}
          setDueAmount={setDueAmount}
          setReferredById={setReferredById}
          setShowForm={setShowForm}
        />
      )}

      {/* Delete Modal */}
      {showDeleteModal && (
        <div
          className="fixed inset-0  bg-opacity-50 flex justify-center items-center z-50"
          style={{ background: "rgba(1, 1, 1, 0.52)" }}
        >
          <div className="bg-white p-6 rounded-lg w-full max-w-md">
            <h2 className="text-lg font-semibold mb-4">Confirm Delete</h2>
            <p className="mb-2">Type borrower's name to confirm deletion:</p>
            <input
              value={deleteConfirmName}
              onChange={(e) => setDeleteConfirmName(e.target.value)}
              className="w-full border p-2 mb-4"
            />
            <div className="flex justify-end gap-2">
              <button
                onClick={() => setShowDeleteModal(false)}
                className="px-4 py-2 bg-gray-500 text-white rounded"
              >
                Cancel
              </button>
              <button
                onClick={confirmDelete}
                className="px-4 py-2 bg-red-600 text-white rounded"
              >
                Confirm Delete
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
