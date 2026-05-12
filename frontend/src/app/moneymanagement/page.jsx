"use client";

import React, { useEffect, useState } from "react";
import { ToastContainer, toast } from "react-toastify";
import { jwtDecode } from "jwt-decode";
import JWTToken from "@/hooks/useJwtToken";

const incomeCategories = [
  { value: "CREDIT_CAPITIAL_AMOUNT", label: "Capital Amount" },
];

const expenseCategories = [
  { value: "DEBIT_EXPENSES", label: "Expenses" },
];

const modeOptions = [
  { value: "CASH", label: "Cash" },
  { value: "UPI", label: "UPI" },
  { value: "BANK_TRANSFER", label: "Bank" },
];

const formatDate = (value) =>
  new Date(value).toLocaleDateString("en-GB", {
    day: "2-digit",
    month: "short",
    year: "numeric",
  });

const formatDateTime = (value) =>
  new Date(value).toLocaleString("en-GB", {
    day: "2-digit",
    month: "short",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit",
  });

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

const buildTransactionTimestamp = (selectedDate) => {
  const now = new Date();
  const [year, month, day] = selectedDate.split("-").map(Number);
  const timestamp = new Date(
    year,
    month - 1,
    day,
    now.getHours(),
    now.getMinutes(),
    now.getSeconds(),
    now.getMilliseconds(),
  );
  const pad = (value) => String(value).padStart(2, "0");

  return `${timestamp.getFullYear()}-${pad(timestamp.getMonth() + 1)}-${pad(
    timestamp.getDate(),
  )}T${pad(timestamp.getHours())}:${pad(timestamp.getMinutes())}:${pad(
    timestamp.getSeconds(),
  )}`;
};

const MoneyManagement = () => {
  const jwtToken = JWTToken();

  const [transactions, setTransactions] = useState([]);
  const [type, setType] = useState("income");
  const [category, setCategory] = useState("CREDIT_CAPITIAL_AMOUNT");
  const [amount, setAmount] = useState("");
  const [description, setDescription] = useState("");
  const [date, setDate] = useState("");
  const [mode, setMode] = useState("CASH");
  const [availableDates, setAvailableDates] = useState([]);
  const [branchId, setBranchId] = useState(null);
  const [organizationId, setOrganizationId] = useState(null);
  const [summary, setSummary] = useState({
    openingBalance: 0,
    currentBalance: 0,
    dailyTotalCredit: 0,
    dailyTotalDebit: 0,
  });

  useEffect(() => {
    try {
      if (jwtToken) {
        const decoded = jwtDecode(jwtToken);
        setBranchId(decoded?.branchId);
        setOrganizationId(decoded?.orgId);
      }
    } catch {
      console.error("Invalid token");
    }
  }, [jwtToken]);

  useEffect(() => {
    const dates = [];
    for (let i = 0; i <= 10; i += 1) {
      const currentDate = new Date();
      currentDate.setDate(currentDate.getDate() - i);
      dates.push(toLocalDateInputValue(currentDate));
    }
    setAvailableDates(dates.reverse());
    setDate(dates[10]);
  }, []);

  const fetchTransactions = async () => {
    try {
      const response = await fetch(
        `/api/common/get?targetUrl=${encodeURIComponent(
          `/api/expenses/list?branchId=${branchId}&organization=${organizationId}`,
        )}`,
        {
          headers: {
            "Content-Type": "application/json",
            Authorization: jwtToken,
          },
        },
      );

      const result = await response.json();

      if (!response.ok) {
        toast.error(result.error || "Failed to load");
        return;
      }

      setTransactions(result.content || []);
    } catch {
      toast.error("Failed to load");
    }
  };

  const fetchSummary = async () => {
    try {
      const response = await fetch(
        `/api/common/get?targetUrl=${encodeURIComponent(
          `/api/expenses/summary?branchId=${branchId}&organization=${organizationId}`,
        )}`,
        {
          headers: {
            "Content-Type": "application/json",
            Authorization: jwtToken,
          },
        },
      );

      const result = await response.json();

      if (!response.ok) {
        toast.error(result.error || "Failed to load summary");
        return;
      }

      setSummary({
        openingBalance: Number(result.openingBalance || 0),
        currentBalance: Number(result.currentBalance || 0),
        dailyTotalCredit: Number(result.dailyTotalCredit || 0),
        dailyTotalDebit: Number(result.dailyTotalDebit || 0),
      });
    } catch {
      toast.error("Failed to load summary");
    }
  };

  useEffect(() => {
    if (jwtToken && branchId && organizationId) {
      fetchTransactions();
      fetchSummary();
    }
  }, [jwtToken, branchId, organizationId]);

  const handleTypeChange = (event) => {
    const nextType = event.target.value;
    setType(nextType);
    setCategory(
      nextType === "income"
        ? incomeCategories[0].value
        : expenseCategories[0].value,
    );
  };

  const addTransaction = async () => {
    if (!amount || !description || !date) {
      toast.error("Fill all fields");
      return;
    }

    const payload = {
      organizationId,
      branchId,
      transactionCategory: type === "income" ? 1 : 0,
      transactionType: category,
      amount: Number(amount),
      description,
      transactionTimestamp: buildTransactionTimestamp(date),
      paymentMode: mode,
    };

    try {
      const response = await fetch(
        `/api/common/post?targetUrl=${encodeURIComponent("/api/expenses")}`,
        {
          method: "POST",
          headers: {
            "Content-Type": "application/json",
            Authorization: jwtToken,
          },
          body: JSON.stringify(payload),
        },
      );

      const result = await response.json();

      if (!response.ok) {
        toast.error(result.error || "Failed to add transaction");
        return;
      }

      toast.success("Transaction added");
      setAmount("");
      setDescription("");
      setMode("CASH");
      fetchTransactions();
      fetchSummary();
    } catch {
      toast.error("Something went wrong");
    }
  };

  const currentCategories =
    type === "income" ? incomeCategories : expenseCategories;
  const sortedTransactions = [...transactions].sort(
    (left, right) =>
      new Date(right.transactionTimestamp).getTime() -
      new Date(left.transactionTimestamp).getTime(),
  );

  return (
    <>
      <div className="rounded-md bg-white p-4">
        <h1 className="mb-4 text-xl font-bold">Money Management</h1>

        <div className="mb-4 grid grid-cols-1 gap-3 md:grid-cols-3">
          <div className="rounded-md border border-gray-200 bg-gray-50 p-3">
            <p className="text-xs uppercase tracking-wide text-gray-500">
              Current Balance
            </p>
            <p
              className={`mt-1 text-2xl font-bold ${
                summary.currentBalance < 0 ? "text-red-600" : "text-green-700"
              }`}
            >
              {formatCurrency(summary.currentBalance)}
            </p>
          </div>

          <div className="rounded-md border border-gray-200 bg-gray-50 p-3">
            <p className="text-xs uppercase tracking-wide text-gray-500">
              Today's Credit
            </p>
            <p className="mt-1 text-lg font-semibold text-green-700">
              {formatCurrency(summary.dailyTotalCredit)}
            </p>
          </div>

          <div className="rounded-md border border-gray-200 bg-gray-50 p-3">
            <p className="text-xs uppercase tracking-wide text-gray-500">
              Today's Debit
            </p>
            <p className="mt-1 text-lg font-semibold text-red-600">
              {formatCurrency(summary.dailyTotalDebit)}
            </p>
          </div>
        </div>

        <div className="mb-4 flex flex-wrap items-center gap-3">
          <select
            value={type}
            onChange={handleTypeChange}
            className="rounded border border-gray-200 p-2"
          >
            <option value="income">Income</option>
            <option value="expense">Expense</option>
          </select>

          <select
            value={category}
            onChange={(event) => setCategory(event.target.value)}
            className="rounded border border-gray-200 p-2"
          >
            {currentCategories.map((item) => (
              <option key={item.value} value={item.value}>
                {item.label}
              </option>
            ))}
          </select>

          <input
            type="number"
            placeholder="Amount"
            className="rounded border border-gray-200 p-2"
            value={amount}
            onChange={(event) => setAmount(event.target.value)}
          />

          <input
            placeholder="Description"
            className="rounded border border-gray-200 p-2"
            value={description}
            onChange={(event) => setDescription(event.target.value)}
          />

          <select
            value={mode}
            onChange={(event) => setMode(event.target.value)}
            className="rounded border border-gray-200 p-2"
          >
            {modeOptions.map((item) => (
              <option key={item.value} value={item.value}>
                {item.label}
              </option>
            ))}
          </select>

          <select
            value={date}
            onChange={(event) => setDate(event.target.value)}
            className="rounded border border-gray-200 p-2"
          >
            {availableDates.map((item) => (
              <option key={item} value={item}>
                {formatDate(item)}
              </option>
            ))}
          </select>

          <button
            onClick={addTransaction}
            className="min-w-24 rounded bg-blue-600 px-4 py-2 text-white"
          >
            Add
          </button>
        </div>

        <table className="w-full border border-gray-200 text-sm">
          <thead className="bg-gray-100">
            <tr>
              <th className="border border-gray-200 p-1">Date</th>
              <th className="border border-gray-200 p-1">Category</th>
              <th className="border border-gray-200 p-1">Type</th>
              <th className="border border-gray-200 p-1">Mode</th>
              <th className="border border-gray-200 p-1">Description</th>
              <th className="border border-gray-200 p-1">Amount</th>
            </tr>
          </thead>

          <tbody>
            {sortedTransactions.length === 0 ? (
              <tr>
                <td colSpan={6} className="py-2 text-center">
                  No transactions found
                </td>
              </tr>
            ) : (
              sortedTransactions.map((transaction, index) => (
                <tr key={index}>
                  <td className="border border-gray-200 p-1">
                    {formatDateTime(transaction.transactionTimestamp)}
                  </td>
                  <td className="border border-gray-200 p-1">
                    {Number(transaction.transactionCategory) === 1
                      ? "Income"
                      : "Expense"}
                  </td>
                  <td className="border border-gray-200 p-1">
                    {transaction.transactionType}
                  </td>
                  <td className="border border-gray-200 p-1">
                    {transaction.paymentMode === "BANK_TRANSFER"
                      ? "Bank"
                      : transaction.paymentMode || "-"}
                  </td>
                  <td className="border border-gray-200 p-1">
                    {transaction.description}
                  </td>
                  <td className="border border-gray-200 p-1">
                    {formatCurrency(transaction.amount)}
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>

      <ToastContainer position="top-right" autoClose={3000} />
    </>
  );
};

export default MoneyManagement;
