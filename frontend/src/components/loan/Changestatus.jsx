"use client";

import { useEffect, useMemo } from "react";

const FIELD_CONFIG = {
  PRE_CLOSE: [
    { key: "paidDate", label: "Paid Date", type: "date" },
    { key: "dueAmountPaying", label: "Due Amount Paying", type: "number" },
    { key: "preClosureCharges", label: "Pre-Closure Charges", type: "number" },
    {
      key: "paymentMode",
      label: "Payment Mode",
      type: "select",
      options: ["CASH", "BANK_TRANSFER", "UPI", "CARD"],
    },
    { key: "paymentReference", label: "Payment Reference", type: "text" },
    { key: "paymentReceipt", label: "Payment Receipt", type: "text" },
  ],

  CEASED: [
    { key: "ceasingDate", label: "Ceasing Date", type: "date" },
    { key: "ceasingPersonName", label: "Person Name", type: "text" },
    { key: "ceasingCharges", label: "Ceasing Charges", type: "number" },
    {
      key: "vehiclePlaceAddress",
      label: "Vehicle Placed Address",
      type: "textarea",
    },
  ],

  AUCTION: [
    { key: "auctionDate", label: "Auction Date", type: "date" },
    { key: "buyerName", label: "Buyer Name", type: "text" },
    { key: "buyerMobileNumber", label: "Buyer Mobile Number", type: "tel" },
    { key: "auctionAmount", label: "Auction Amount", type: "number" },
  ],
  ACTIVE: [],
};

const ChangeStatusModal = ({
  loan,
  formValues,
  errors,
  onChange,
  onCancel,
  onSubmit,
  setTotalPayable
}) => {
  const activeFields = FIELD_CONFIG[formValues.newStatus] || [];
  

  // Auto-calculate dueAmountPaying when PRE_CLOSE selected
  useEffect(() => {
    if (formValues.newStatus === "PRE_CLOSE" && loan?.installments?.length) {
      const totalDue = loan.installments.reduce(
        (sum, i) => sum + ((i.amountDue ?? 0) - (i.amountPaid ?? 0)),
        0
      );
      setTotalPayable(totalDue);
      if (!formValues.dueAmountPaying) {
        onChange({
          ...formValues,
          dueAmountPaying: totalDue.toFixed(2),
        });
      }
    }
  }, [formValues.newStatus]);

  // Auto-clear irrelevant fields whenever newStatus changes
  useEffect(() => {
    const keep = ["newStatus", "remarks", ...activeFields.map((f) => f.key)];

    const cleaned = Object.fromEntries(
      Object.entries(formValues).filter(([key]) => keep.includes(key))
    );

    onChange(cleaned);
  }, [formValues.newStatus]);

  const totalToPay = useMemo(() => {
    return (
      (parseFloat(formValues.dueAmountPaying) || 0) +
      (parseFloat(formValues.preClosureCharges) || 0)
    );
  }, [formValues.dueAmountPaying, formValues.preClosureCharges]);

  const renderField = (field) => {
    const value = formValues[field.key] || "";

    // TEXT / NUMBER / DATE / TEL inputs
    if (["text", "number", "date", "tel"].includes(field.type)) {
      return (
        <label key={field.key} className="col-span-1">
          {field.label} <span className="text-red-500">*</span>
          <input
            type={field.type}
            className="w-full border border-gray-300 rounded p-2 mt-1"
            value={value}
            onChange={(e) =>
              onChange({ ...formValues, [field.key]: e.target.value })
            }
          />
          {errors[field.key] && (
            <p className="text-red-500 text-xs mt-1">{errors[field.key]}</p>
          )}
        </label>
      );
    }

    // SELECT
    if (field.type === "select") {
      return (
        <label key={field.key} className="col-span-1">
          {field.label} <span className="text-red-500">*</span>
          <select
            className="w-full border border-gray-300 rounded p-2 mt-1"
            value={value}
            onChange={(e) =>
              onChange({ ...formValues, [field.key]: e.target.value })
            }
          >
            <option value="">Select</option>
            {field.options.map((opt) => (
              <option key={opt} value={opt}>
                {opt}
              </option>
            ))}
          </select>
          {errors[field.key] && (
            <p className="text-red-500 text-xs mt-1">{errors[field.key]}</p>
          )}
        </label>
      );
    }

    // TEXTAREA
    if (field.type === "textarea") {
      return (
        <label key={field.key} className="col-span-2">
          {field.label} <span className="text-red-500">*</span>
          <textarea
            rows={3}
            className="w-full border border-gray-300 rounded p-2 mt-1"
            value={value}
            onChange={(e) =>
              onChange({ ...formValues, [field.key]: e.target.value })
            }
          />
          {errors[field.key] && (
            <p className="text-red-500 text-xs mt-1">{errors[field.key]}</p>
          )}
        </label>
      );
    }
  };

  return (
    <div
      className="fixed inset-0 bg-black/50 flex justify-center items-center z-50"
      role="dialog"
      aria-modal="true"
    >
      <form
        onSubmit={onSubmit}
        className="bg-white p-6 rounded-lg w-full max-w-3xl grid grid-cols-2 gap-3 overflow-y-auto max-h-[90vh]"
      >
        <h2 className="col-span-2 text-xl font-bold mb-2">
          Change Loan Status
        </h2>

        {/* NEW STATUS DROPDOWN */}
        <label className="col-span-1">
          New Status <span className="text-red-500">*</span>
          <select
            className="w-full border border-gray-300 rounded p-2 mt-1"
            value={formValues.newStatus}
            onChange={(e) =>
              onChange({ ...formValues, newStatus: e.target.value })
            }
          >
            <option value="">Select Status</option>
            <option value="PRE_CLOSE">Pre Close Loan</option>
            <option value="CEASED">Cease Vehicle</option>
            <option value="AUCTION">Auction</option>
            <option value="ACTIVE">Active</option>
          </select>
          {errors.newStatus && (
            <p className="text-red-500 text-xs mt-1">{errors.newStatus}</p>
          )}
        </label>

        {/* REMARKS */}
        <label className="col-span-1">
          Remarks <span className="text-red-500">*</span>
          <textarea
            className="w-full border border-gray-300 rounded p-2 mt-1"
            rows={2}
            value={formValues.remarks || ""}
            onChange={(e) =>
              onChange({ ...formValues, remarks: e.target.value })
            }
          />
          {errors.remarks && (
            <p className="text-red-500 text-xs mt-1">{errors.remarks}</p>
          )}
        </label>

        {/* EXTRA INFO FOR PRE_CLOSE */}
        {formValues.newStatus === "PRE_CLOSE" && (
          <div className="col-span-2 bg-gray-50 p-2 rounded text-sm mb-1 flex justify-between">
            <span>Total Remaining Due:</span>
            <span className="font-semibold">
              ₹
              {loan?.installments
                ? loan.installments
                    .reduce(
                      (sum, i) =>
                        sum + ((i.amountDue ?? 0) - (i.amountPaid ?? 0)),
                      0
                    )
                    .toLocaleString("en-IN")
                : "0.00"}
            </span>
          </div>
        )}

        {/* DYNAMIC FIELDS */}
        {activeFields.map((f) => renderField(f))}

        {/* SHOW TOTAL PAYABLE FOR PRE_CLOSE */}
        {formValues.newStatus === "PRE_CLOSE" && (
          <div className="col-span-2 text-right text-sm bg-gray-100 p-2 rounded">
            <span className="font-medium">Total Payable: </span>₹{" "}
            {totalToPay.toLocaleString("en-IN")}
          </div>
        )}

        {/* BUTTONS */}
        <div className="col-span-2 flex justify-end gap-2 mt-4">
          <button
            type="button"
            onClick={onCancel}
            className="px-4 py-2 bg-gray-300 rounded hover:bg-gray-400"
          >
            Cancel
          </button>

          <button
            type="submit"
            className="px-4 py-2 bg-blue-600 text-white rounded hover:bg-blue-700"
          >
            {formValues.newStatus === "PRE_CLOSE"
              ? "Submit & Close Loan"
              : formValues.newStatus === "CEASED"
              ? "Submit Cease Details"
              : "Update Status"}
          </button>
        </div>
      </form>
    </div>
  );
};

export default ChangeStatusModal;
