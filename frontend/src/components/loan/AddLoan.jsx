"use client";

import Select from "react-select";
import JWTToken from "@/hooks/useJwtToken";
import { useState, useEffect, useRef } from "react";

const toLocalDateInputValue = (value) => {
  if (!value) return "";
  const date = value instanceof Date ? value : new Date(value);
  const pad = (part) => String(part).padStart(2, "0");
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(
    date.getDate(),
  )}`;
};

const AddLoan = ({
  handleFormSubmit,
  editLoan,
  selectedOption,
  setSelectedOption,
  loanAmount,
  setLoanAmount,
  interestPerMonth,
  setInterestPerMonth,
  loanInstallments,
  setLoanInstallments,
  loandocumentcharges,
  setLoandocumentcharges,
  commissioncharges,
  setCommissioncharges,
  overduePercentage,
  setOverduePercentage,
  penaltyFixedAmount,
  setPenaltyFixedAmount,
  dueAmount,
  setDueAmount,
  setReferredById,
  setShowForm,
}) => {
  const jwtToken = JWTToken();
  const options = [
    { value: "agent", label: "Agent" },
    { value: "consultant", label: "Consultant" },
    { value: "mechanic", label: "Mechanic" },
    { value: "showroom", label: "Showroom" },
    { value: "direct_customer", label: "Direct customer" },
  ];
  const [referencedetails, setReferencedetails] = useState();
  const [loading, setLoading] = useState(false);
  const [errors, setErrors] = useState({});

  const lastEdited = useRef("inputs"); // "inputs" or "due"

  // Fetch referrer details
  const fetchReference = async () => {
    try {
      setLoading(true);
      if (selectedOption?.value !== "direct_customer") {
        const response = await fetch(
          `/api/common/get?targetUrl=${encodeURIComponent(
            `/api/${selectedOption.value}s/getAll`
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
        if (!response.ok) throw new Error("Failed to fetch data");
        setReferencedetails(result);
      }
    } catch (err) {
      console.error("Error fetching agents:", err.message);
      setErrors({ api: err.message });
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (selectedOption && jwtToken) {
      fetchReference();
    }
  }, [selectedOption, jwtToken]);

  // 🔹 Forward Calculation: update due amount when interest or loan changes
  useEffect(() => {
    if (lastEdited.current === "inputs") {
      if (loanAmount > 0 && interestPerMonth >= 0 && loanInstallments > 0) {
        const totalPayable =
          loanAmount + loanAmount * (interestPerMonth / 100) * loanInstallments;
        setDueAmount(totalPayable / loanInstallments);
      } else {
        setDueAmount(0);
      }
    }
  }, [loanAmount, interestPerMonth, loanInstallments]);

  // 🔹 Reverse Calculation: update interest% when due amount changes manually
  useEffect(() => {
    if (lastEdited.current === "due") {
      if (loanAmount > 0 && loanInstallments > 0) {
        const newInterest =
          ((dueAmount * loanInstallments - loanAmount) /
            loanAmount /
            loanInstallments) *
          100;
        setInterestPerMonth(Number(newInterest.toFixed(2)));
      }
    }
  }, [dueAmount]);

  return (
    <div
      className="fixed inset-0 bg-opacity-50 flex justify-center items-center z-50"
      style={{ background: "rgba(1, 1, 1, 0.52)" }}
    >
      <form
        onSubmit={handleFormSubmit}
        className="bg-white p-6 rounded-lg w-full max-w-5xl grid grid-cols-2 gap-4 overflow-y-auto max-h-[90vh]"
      >
        <h2 className="col-span-2 text-xl font-bold mb-4">
          {editLoan ? "Edit Loan" : "Add Loan"}
        </h2>

        {/* Borrower */}
        <label className="col-span-2 font-semibold">Borrower</label>
        <label>
          Name <span className="text-red-500">*</span>
          <input
            required
            name="borrowerName"
            placeholder="Name"
            defaultValue={editLoan?.borrowerName || ""}
            className="border border-gray-300 p-2 w-full rounded"
          />
        </label>
        <label>
          Mobile <span className="text-red-500">*</span>
          <input
            required
            name="borrowerMobile"
            placeholder="Mobile"
            defaultValue={editLoan?.borrowerMobile || ""}
            className="border border-gray-300 p-2 w-full rounded"
          />
        </label>
        <input
          name="borrowerMobile2"
          placeholder="Secondary Mobile"
          defaultValue={editLoan?.borrower?.secondaryMobile || ""}
          className="border border-gray-300 p-2 w-full rounded"
        />
        <textarea
          name="borrowerAddress"
          placeholder="Address"
          defaultValue={editLoan?.borrower?.address || ""}
          className="border border-gray-300 p-2 w-full rounded"
        />
        <input
          name="borrowerAadhaar"
          placeholder="ID Proof"
          defaultValue={editLoan?.borrower?.idProof || ""}
          className="border border-gray-300 p-2 w-full rounded"
        />
        <input
          type="file"
          name="borrowerPhoto"
          className="border border-gray-300 p-2 w-full rounded"
        />

        {/* Guarantor */}
        <label className="col-span-2 font-semibold mt-4">Guarantor</label>
        <label>
          Name <span className="text-red-500">*</span>
          <input
            required
            name="guarantorName"
            placeholder="Name"
            defaultValue={editLoan?.guarantorName || ""}
            className="border border-gray-300 p-2 w-full rounded"
          />
        </label>
        <label>
          Mobile <span className="text-red-500">*</span>
          <input
            required
            name="guarantorMobile"
            placeholder="Mobile"
            defaultValue={editLoan?.guarantorMobile || ""}
            className="border border-gray-300 p-2 w-full rounded"
          />
        </label>
        <input
          name="guarantorMobile2"
          placeholder="Secondary Mobile"
          defaultValue={editLoan?.guarantor?.secondaryMobile || ""}
          className="border border-gray-300 p-2 w-full rounded"
        />
        <textarea
          name="guarantorAddress"
          placeholder="Address"
          defaultValue={editLoan?.guarantor?.address || ""}
          className="border border-gray-300 p-2 w-full rounded"
        />
        <input
          name="guarantorAadhaar"
          placeholder="ID Proof"
          defaultValue={editLoan?.guarantor?.idProof || ""}
          className="border border-gray-300 p-2 w-full rounded"
        />
        <input
          type="file"
          name="guarantorPhoto"
          className="border border-gray-300 p-2 w-full rounded"
        />

        {/* Vehicle */}
        <label className="col-span-2 font-semibold mt-4">Vehicle</label>
        <input
          name="vehicleNumber"
          placeholder="Vehicle Number"
          defaultValue={editLoan?.vehicleNumber || ""}
          className="border border-gray-300 p-2 w-full rounded"
        />
        <input
          name="vehicleModel"
          placeholder="Model"
          defaultValue={editLoan?.makeModel || ""}
          className="border border-gray-300 p-2 w-full rounded"
        />
        <input
          name="chassisNumber"
          placeholder="Chassis Number"
          defaultValue={editLoan?.chassisNumber || ""}
          className="border border-gray-300 p-2 w-full rounded"
        />
        <input
          name="engineNumber"
          placeholder="Engine Number"
          defaultValue={editLoan?.engineNumber || ""}
          className="border border-gray-300 p-2 w-full rounded"
        />
        <input
          name="policeFine"
          placeholder="Police Fine"
          defaultValue={editLoan?.policeFine || ""}
          className="border border-gray-300 p-2 w-full rounded"
        />
        <input
          type="file"
          name="vehiclePhoto"
          className="border border-gray-300 p-2 w-full rounded"
        />

        {/* Referrer */}
        <label className="col-span-2 font-semibold mt-4">Referrer</label>
        <div>
          <label>Referrer Type</label>
          <Select
            value={selectedOption}
            onChange={(option) => {
              setSelectedOption(option);
              setReferredById(null);
              setReferencedetails([]);
            }}
            options={options}
            placeholder="Select Category"
          />
        </div>
        {selectedOption?.value !== "direct_customer" && (
          <div className="col-span-2 ">
            {selectedOption?.value !== "direct_customer" && (
              <>
                <label>Referrer Name</label>
                <Select
                  key={selectedOption?.value}
                  isLoading={loading}
                  options={
                    referencedetails?.map((ref) => ({
                      value: ref.id,
                      label: ref.name,
                    })) || []
                  }
                  placeholder={
                    loading
                      ? "Loading names..."
                      : referencedetails?.length
                      ? "Select Name"
                      : "No data found"
                  }
                  onChange={(selectedRef) => {
                    if (selectedRef) {
                      setReferredById(selectedRef.value);
                    } else {
                      setReferredById(null);
                    }
                  }}
                  maxMenuHeight={150}
                  className="mb-2"
                />
                <label>
                  CO Charges
                  <input
                    required
                    type="text"
                    name="commissioncharges"
                    value={commissioncharges}
                    onInput={(e) => {
                      const value = e.target.value.replace(/[^\d.]/g, "");
                      e.target.value = value;
                      setCommissioncharges(Number(value || 0));
                    }}
                    placeholder="Commission Charges"
                    className="border border-gray-300 p-2 w-full rounded"
                  />
                </label>
              </>
            )}
          </div>
        )}

        {/* Loan */}
        <label className="col-span-2 font-semibold mt-4">Loan</label>

        <label>
          Loan Amount <span className="text-red-500">*</span>
          <input
            required
            type="text"
            name="loanAmount"
            value={loanAmount}
            onInput={(e) => {
              lastEdited.current = "inputs";
              const value = e.target.value.replace(/[^\d.]/g, "");
              e.target.value = value;
              setLoanAmount(Number(value || 0));
            }}
            placeholder="Amount"
            className="border border-gray-300 p-2 w-full rounded"
          />
        </label>

        <label>
          Interest percentage per month <span className="text-red-500">*</span>
          <input
            required
            type="text"
            name="interestpermonth"
            value={interestPerMonth === 0 ? "" : interestPerMonth}
            onChange={(e) => {
              lastEdited.current = "inputs";
              let value = e.target.value.replace(/[^0-9.]/g, "");
              const parts = value.split(".");
              if (parts.length > 2) value = parts[0] + "." + parts[1];
              setInterestPerMonth(value);
            }}
            onBlur={() => {
              setInterestPerMonth(Number(interestPerMonth || 0));
            }}
            placeholder="Interest percentage per month"
            className="border border-gray-300 p-2 w-full rounded"
          />
        </label>

        <label>
          No. of Installments <span className="text-red-500">*</span>
          <input
            required
            type="text"
            name="loanInstallments"
            value={loanInstallments}
            onInput={(e) => {
              lastEdited.current = "inputs";
              const value = e.target.value.replace(/[^\d]/g, "");
              e.target.value = value;
              setLoanInstallments(Number(value || 0));
            }}
            placeholder="No. of Installments"
            className="border border-gray-300 p-2 w-full rounded"
          />
        </label>

        <label>
          Due per month <span className="text-red-500">*</span>
          <input
            type="text"
            name="dueamount"
            value={dueAmount}
            onInput={(e) => {
              lastEdited.current = "due";
              const value = e.target.value.replace(/[^\d.]/g, "");
              e.target.value = value;
              setDueAmount(Number(value || 0));
            }}
            placeholder="Due per month"
            className="border border-gray-300 p-2 w-full rounded"
          />
        </label>
        <label>
          Total Paying Amount
          <div className="border border-gray-300 p-2 w-full rounded bg-gray-200">
            {dueAmount * loanInstallments}
          </div>
        </label>

        <label>
          Start Date <span className="text-red-500">*</span>
          <input
            required
            type="date"
            name="loanStartDate"
            defaultValue={
              editLoan?.installmentDueDate
                ? toLocalDateInputValue(editLoan.installmentDueDate)
                : ""
            }
            className="border border-gray-300 p-2 w-full rounded"
          />
        </label>

        <label>
          Document Charges
          <input
            required
            type="text"
            name="loandocumentcharges"
            value={loandocumentcharges}
            onInput={(e) => {
              const value = e.target.value.replace(/[^\d.]/g, "");
              e.target.value = value;
              setLoandocumentcharges(Number(value || 0));
            }}
            placeholder="Document Charges"
            className="border border-gray-300 p-2 w-full rounded"
          />
        </label>

        <label>
          Overdue Percentage Per Day
          <input
            type="text"
            name="overduePercentage"
            value={overduePercentage === 0 ? "" : overduePercentage}
            onChange={(e) => {
              let value = e.target.value.replace(/[^0-9.]/g, "");
              const parts = value.split(".");
              if (parts.length > 2) value = parts[0] + "." + parts[1];
              setOverduePercentage(value);
            }}
            onBlur={() => {
              setOverduePercentage(Number(overduePercentage || 0));
            }}
            placeholder="Overdue % per day"
            className="border border-gray-300 p-2 w-full rounded"
          />
        </label>

        <label>
          Penalty Fixed Amount Per Day
          <input
            type="text"
            name="penaltyFixedAmount"
            value={penaltyFixedAmount}
            onInput={(e) => {
              const value = e.target.value.replace(/[^\d.]/g, "");
              e.target.value = value;
              setPenaltyFixedAmount(Number(value || 0));
            }}
            placeholder="Penalty fixed amount per day"
            className="border border-gray-300 p-2 w-full rounded"
          />
        </label>

        <div className="col-span-2 flex justify-end gap-2 mt-4">
          <button
            type="button"
            onClick={() => {
              setShowForm(false);
              setLoanAmount(0);
              setInterestPerMonth(0);
              setLoanInstallments(0);
              setDueAmount(0);
              setLoandocumentcharges(0);
              setCommissioncharges(0);
              setOverduePercentage(0);
              setPenaltyFixedAmount(0);
              setReferredById(null);
              setReferencedetails([]);
            }}
            className="px-4 py-2 bg-gray-400 text-white rounded"
          >
            Cancel
          </button>
          <button
            type="submit"
            className="px-4 py-2 bg-green-600 text-white rounded"
          >
            {editLoan ? "Update Loan" : "Add Loan"}
          </button>
        </div>
      </form>
    </div>
  );
};

export default AddLoan;
