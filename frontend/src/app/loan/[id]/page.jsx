"use client";

import { useEffect, useMemo, useState } from "react";
import Link from "next/link";
import { useParams } from "next/navigation";
import { ToastContainer, toast } from "react-toastify";
import JWTToken from "@/hooks/useJwtToken";

const formatCurrency = (value) =>
  new Intl.NumberFormat("en-IN", {
    style: "currency",
    currency: "INR",
    maximumFractionDigits: 2,
  }).format(Number(value || 0));

const toLocalDateInputValue = (value = new Date()) => {
  const date = value instanceof Date ? value : new Date(value);
  const pad = (part) => String(part).padStart(2, "0");
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(
    date.getDate(),
  )}`;
};

const formatDate = (value) => {
  if (!value) return "-";
  return new Date(value).toLocaleDateString("en-GB", {
    day: "2-digit",
    month: "short",
    year: "numeric",
  });
};

const formatDateTime = (value) => {
  if (!value) return "-";
  return new Date(value).toLocaleString("en-GB", {
    day: "2-digit",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });
};

const DetailCard = ({ title, children }) => (
  <div className="rounded-md border border-gray-200 bg-white p-4">
    <h2 className="mb-3 text-lg font-semibold">{title}</h2>
    <div className="grid gap-2 text-sm">{children}</div>
  </div>
);

const DetailRow = ({ label, value }) => (
  <div className="grid grid-cols-[160px_1fr] gap-3">
    <span className="font-medium text-gray-600">{label}</span>
    <span>{value || "-"}</span>
  </div>
);

export default function LoanDetailPage() {
  const { id } = useParams();
  const jwtToken = JWTToken();
  const [loan, setLoan] = useState(null);
  const [loading, setLoading] = useState(true);
  const [paymentDrafts, setPaymentDrafts] = useState({});
  const [savingInstallmentId, setSavingInstallmentId] = useState(null);

  const fetchLoanDetail = async () => {
    if (!jwtToken || !id) return;

    try {
      setLoading(true);
      const response = await fetch(
        `/api/common/get?targetUrl=${encodeURIComponent(`/api/loans/${id}/detail`)}`,
        {
          headers: {
            "Content-Type": "application/json",
            Authorization: jwtToken,
          },
        },
      );

      const result = await response.json();

      if (!response.ok) {
        toast.error(result.error || "Failed to load loan detail");
        setLoan(null);
        return;
      }

      setLoan(result);
    } catch {
      toast.error("Failed to load loan detail");
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchLoanDetail();
  }, [jwtToken, id]);

  useEffect(() => {
    if (!loan?.installments) return;

    const nextDrafts = {};
    loan.installments.forEach((installment) => {
      const remaining = Number(
        installment.amountRemaining ??
          Number(installment.amountDue || 0) +
            Number(installment.penaltyAmount || 0) -
            Number(installment.amountPaid || 0),
      );
      const latestPayment = installment.paymentHistory?.[0];

      nextDrafts[installment.installmentId] = {
        paidAmount:
          Number(installment.amountPaid || 0) > 0
            ? String(installment.amountPaid || 0)
            : "",
        mode: latestPayment?.paymentMode || "CASH",
        status: installment.isPaid ? "PAID" : "PENDING",
        amountRemaining: Math.max(remaining, 0),
      };
    });

    setPaymentDrafts(nextDrafts);
  }, [loan]);

  const installmentRows = useMemo(
    () => [...(loan?.installments || [])].sort((left, right) => left.installmentNumber - right.installmentNumber),
    [loan],
  );

  const updateDraft = (installmentId, key, value) => {
    setPaymentDrafts((current) => {
      const existing = current[installmentId] || {};
      const updated = { ...existing, [key]: value };

      if (key === "status" && value === "PAID") {
        updated.paidAmount = String(existing.amountRemaining ?? "");
      }

      return {
        ...current,
        [installmentId]: updated,
      };
    });
  };

  const saveInstallmentPayment = async (installment) => {
    const draft = paymentDrafts[installment.installmentId];
    if (!draft) return;

    const paidAmount = Number(draft.paidAmount || 0);
    const amountRemaining = Number(draft.amountRemaining || 0);

    if (paidAmount <= 0) {
      toast.error("Enter paid amount");
      return;
    }

    if (paidAmount > amountRemaining) {
      toast.error("Paid amount cannot exceed remaining due");
      return;
    }

    if (draft.status === "PAID" && paidAmount !== amountRemaining) {
      toast.error("To mark status as paid, enter the full remaining amount");
      return;
    }

    try {
      setSavingInstallmentId(installment.installmentId);
      const response = await fetch(
        `/api/common/post?targetUrl=${encodeURIComponent("/api/loans/payInstallment")}`,
        {
          method: "POST",
          headers: {
            "Content-Type": "application/json",
            Authorization: jwtToken,
          },
          body: JSON.stringify({
            loanId: loan.loanId,
            installmentId: installment.installmentId,
            paidDate: toLocalDateInputValue(),
            amount: paidAmount,
            fineAmount: 0,
            paymentMode: draft.mode,
            paymentReference: "",
            installmentRecipit: "",
          }),
        },
      );

      const result = await response.json();

      if (!response.ok) {
        toast.error(result.error || "Failed to save installment");
        return;
      }

      toast.success(result.message || "Installment updated");
      await fetchLoanDetail();
    } catch {
      toast.error("Failed to save installment");
    } finally {
      setSavingInstallmentId(null);
    }
  };

  return (
    <div className="min-h-screen bg-white p-6">
      <div className="mb-6 flex items-center justify-between">
        <div>
          <Link href="/loan-list" className="text-sm text-blue-600">
            Back to Loan List
          </Link>
          <h1 className="mt-2 text-2xl font-bold">Loan Detail</h1>
          <p className="text-sm text-gray-500">
            HP Number: {loan?.hpNumber || id}
          </p>
        </div>
      </div>

      {loading ? (
        <div className="rounded-md border border-gray-200 bg-white p-6 text-sm text-gray-500">
          Loading loan detail...
        </div>
      ) : !loan ? (
        <div className="rounded-md border border-gray-200 bg-white p-6 text-sm text-gray-500">
          Loan detail not found.
        </div>
      ) : (
        <div className="space-y-6">
          <div className="grid gap-4 md:grid-cols-4">
            <div className="rounded-md border border-gray-200 bg-gray-50 p-4">
              <p className="text-xs uppercase tracking-wide text-gray-500">Loan Amount</p>
              <p className="mt-1 text-xl font-bold">{formatCurrency(loan.loanAmount)}</p>
            </div>
            <div className="rounded-md border border-gray-200 bg-gray-50 p-4">
              <p className="text-xs uppercase tracking-wide text-gray-500">Overall Paid</p>
              <p className="mt-1 text-xl font-bold text-green-700">{formatCurrency(loan.overallPaidAmount)}</p>
            </div>
            <div className="rounded-md border border-gray-200 bg-gray-50 p-4">
              <p className="text-xs uppercase tracking-wide text-gray-500">Overall Due</p>
              <p className="mt-1 text-xl font-bold text-red-600">{formatCurrency(loan.overallDueAmount)}</p>
            </div>
            <div className="rounded-md border border-gray-200 bg-gray-50 p-4">
              <p className="text-xs uppercase tracking-wide text-gray-500">Status</p>
              <p className="mt-1 text-xl font-bold">{loan.status || "-"}</p>
            </div>
          </div>

          <div className="grid gap-4 md:grid-cols-2">
            <DetailCard title="Loan Info">
              <DetailRow label="HP Number" value={loan.hpNumber} />
              <DetailRow label="Start Date" value={formatDate(loan.installmentStartDate)} />
              <DetailRow label="Installments" value={loan.numberOfInstallments} />
              <DetailRow label="Document Charges" value={formatCurrency(loan.documentCharges)} />
              <DetailRow label="Commission" value={formatCurrency(loan.commission)} />
              <DetailRow label="Total Interest" value={formatCurrency(loan.totalInterestAmount)} />
              <DetailRow label="Overdue % / Day" value={`${loan.overduePercentage || 0}%`} />
              <DetailRow label="Penalty / Day" value={formatCurrency(loan.penaltyFixedAmount)} />
              <DetailRow label="Referral Type" value={loan.referredByType} />
              <DetailRow label="Referral Name" value={loan.referredByName} />
            </DetailCard>

            <DetailCard title="Borrower">
              <DetailRow label="Name" value={loan.borrower?.name} />
              <DetailRow label="Primary Mobile" value={loan.borrower?.primaryMobile} />
              <DetailRow label="Secondary Mobile" value={loan.borrower?.secondaryMobile} />
              <DetailRow label="Address" value={loan.borrower?.address} />
              <DetailRow label="ID Proof" value={loan.borrower?.idProof} />
            </DetailCard>

            <DetailCard title="Guarantor">
              <DetailRow label="Name" value={loan.guarantor?.name} />
              <DetailRow label="Mobile" value={loan.guarantor?.mobile} />
              <DetailRow label="Secondary Mobile" value={loan.guarantor?.secondaryMobile} />
              <DetailRow label="Address" value={loan.guarantor?.address} />
              <DetailRow label="ID Proof" value={loan.guarantor?.idProof} />
            </DetailCard>

            <DetailCard title="Vehicle">
              <DetailRow label="Vehicle Number" value={loan.vehicle?.vehicleNumber} />
              <DetailRow label="Make / Model" value={loan.vehicle?.makeModel} />
              <DetailRow label="Chassis Number" value={loan.vehicle?.chassisNumber} />
              <DetailRow label="Engine Number" value={loan.vehicle?.engineNumber} />
              <DetailRow label="Police Fine" value={formatCurrency(loan.vehicle?.policeFine)} />
            </DetailCard>
          </div>

          <div className="rounded-md border border-gray-200 bg-white p-4">
            <h2 className="mb-3 text-lg font-semibold">Installments</h2>
            <div className="overflow-x-auto">
              <table className="w-full border border-gray-200 text-sm">
                <thead className="bg-gray-100">
                  <tr>
                    <th className="border border-gray-200 p-2">No</th>
                    <th className="border border-gray-200 p-2">Due Date</th>
                    <th className="border border-gray-200 p-2">Principal</th>
                    <th className="border border-gray-200 p-2">Interest</th>
                    <th className="border border-gray-200 p-2">Amount Due</th>
                    <th className="border border-gray-200 p-2">Overdue Days</th>
                    <th className="border border-gray-200 p-2">Penalty</th>
                    <th className="border border-gray-200 p-2">Total Amount</th>
                    <th className="border border-gray-200 p-2">Paid</th>
                    <th className="border border-gray-200 p-2">Mode</th>
                    <th className="border border-gray-200 p-2">Status</th>
                    <th className="border border-gray-200 p-2">Action</th>
                  </tr>
                </thead>
                <tbody>
                  {installmentRows.length === 0 ? (
                    <tr>
                      <td colSpan={13} className="p-3 text-center text-gray-500">
                        No installments found
                      </td>
                    </tr>
                  ) : (
                    installmentRows.map((installment) => (
                      <tr key={installment.installmentId}>
                        {(() => {
                          const isSaved = Number(installment.amountPaid || 0) > 0;
                          const latestPayment = installment.paymentHistory?.[0];
                          const amountDue = Number(installment.amountDue || 0);
                          const penaltyAmount = Number(installment.penaltyAmount || 0);
                          const totalAmount = Math.max(amountDue + penaltyAmount, 0);

                          return (
                            <>
                        <td className="border border-gray-200 p-2">{installment.installmentNumber}</td>
                        <td className="border border-gray-200 p-2">{formatDate(installment.dueDate)}</td>
                        <td className="border border-gray-200 p-2">{formatCurrency(installment.principalAmount)}</td>
                        <td className="border border-gray-200 p-2">{formatCurrency(installment.interestAmount)}</td>
                        <td className="border border-gray-200 p-2">{formatCurrency(installment.amountDue)}</td>
                        <td className="border border-gray-200 p-2">{installment.overdueDays || 0}</td>
                        <td className="border border-gray-200 p-2">{formatCurrency(installment.penaltyAmount)}</td>
                        <td className="border border-gray-200 p-2">{formatCurrency(totalAmount)}</td>
                        <td className="border border-gray-200 p-2">
                          {isSaved ? (
                            <span>{formatCurrency(installment.amountPaid)}</span>
                          ) : (
                            <input
                              type="number"
                              min="0"
                              step="0.01"
                              value={paymentDrafts[installment.installmentId]?.paidAmount || ""}
                              onChange={(event) =>
                                updateDraft(installment.installmentId, "paidAmount", event.target.value)
                              }
                              className="w-28 rounded border border-gray-300 px-2 py-1"
                            />
                          )}
                        </td>
                        <td className="border border-gray-200 p-2">
                          {isSaved ? (
                            <span>
                              {latestPayment?.paymentMode === "BANK_TRANSFER"
                                ? "Bank"
                                : latestPayment?.paymentMode || "-"}
                            </span>
                          ) : (
                            <select
                              value={paymentDrafts[installment.installmentId]?.mode || "CASH"}
                              onChange={(event) =>
                                updateDraft(installment.installmentId, "mode", event.target.value)
                              }
                              className="rounded border border-gray-300 px-2 py-1"
                            >
                              <option value="CASH">Cash</option>
                              <option value="UPI">UPI</option>
                              <option value="BANK_TRANSFER">Bank</option>
                            </select>
                          )}
                        </td>
                        <td className="border border-gray-200 p-2">
                          {isSaved ? (
                            <span>{installment.status || (installment.paid ? "Paid" : "Pending")}</span>
                          ) : (
                            <select
                              value={paymentDrafts[installment.installmentId]?.status || "PENDING"}
                              onChange={(event) =>
                                updateDraft(installment.installmentId, "status", event.target.value)
                              }
                              className="rounded border border-gray-300 px-2 py-1"
                            >
                              <option value="PENDING">Pending</option>
                              <option value="PAID">Paid</option>
                            </select>
                          )}
                        </td>
                        <td className="border border-gray-200 p-2">
                          {isSaved ? (
                            <span className="text-gray-500">Saved</span>
                          ) : (
                            <button
                              onClick={() => saveInstallmentPayment(installment)}
                              disabled={savingInstallmentId === installment.installmentId}
                              className="rounded bg-blue-600 px-3 py-1 text-white disabled:cursor-not-allowed disabled:bg-gray-400"
                            >
                              {savingInstallmentId === installment.installmentId ? "Saving..." : "Save"}
                            </button>
                          )}
                        </td>
                            </>
                          );
                        })()}
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
            </div>
          </div>

          <div className="rounded-md border border-gray-200 bg-white p-4">
            <h2 className="mb-3 text-lg font-semibold">Status History</h2>
            <div className="overflow-x-auto">
              <table className="w-full border border-gray-200 text-sm">
                <thead className="bg-gray-100">
                  <tr>
                    <th className="border border-gray-200 p-2">Date</th>
                    <th className="border border-gray-200 p-2">Status</th>
                    <th className="border border-gray-200 p-2">Remarks</th>
                  </tr>
                </thead>
                <tbody>
                  {(loan.statusHistory || []).length === 0 ? (
                    <tr>
                      <td colSpan={3} className="p-3 text-center text-gray-500">
                        No status history found
                      </td>
                    </tr>
                  ) : (
                    loan.statusHistory.map((entry, index) => (
                      <tr key={`${entry.changedAt || index}-${index}`}>
                        <td className="border border-gray-200 p-2">{formatDateTime(entry.changedAt)}</td>
                        <td className="border border-gray-200 p-2">{entry.status}</td>
                        <td className="border border-gray-200 p-2">{entry.remarks || "-"}</td>
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
            </div>
          </div>
        </div>
      )}

      <ToastContainer position="top-right" autoClose={3000} theme="light" />
    </div>
  );
}
