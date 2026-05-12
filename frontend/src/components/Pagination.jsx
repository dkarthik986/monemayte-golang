"use client";
const Pagination = ({ page, size, total, onPageChange, onSizeChange }) => {
  const totalPages = Math.ceil(total / size);
  const showArrows = totalPages > 1 && total > 0;
  const numbers = [10, 25, 50, 75, 100];
  const handlePrev = () => {
    if (page > 1) onPageChange(page - 1);
  };
  const handleNext = () => {
    if (page < totalPages) onPageChange(page + 1);
  };
  const getPageNumbers = () => {
    const visiblepages = [];
    if (totalPages <= 7) {
      for (let i = 1; i <= totalPages; i++) {
        visiblepages.push(i);
      }
    } else {
      if (page <= 4) {
        visiblepages.push(1, 2, 3, 4, "...", totalPages);
      } else if (page >= totalPages - 3) {
        visiblepages.push(
          1,
          "...",
          totalPages - 4,
          totalPages - 3,
          totalPages - 2,
          totalPages - 1,
          totalPages
        );
      } else {
        visiblepages.push(
          1,
          "...",
          page - 1,
          page,
          page + 1,
          "...",
          totalPages
        );
      }
    }
    return visiblepages;
  };
  return (
    <div className="flex items-center justify-between mt-4">
      <div className="flex items-center gap-2">
        <span className="text-sm">
          Showing {(page - 1) * size + 1}–{Math.min(page * size, total)} of{" "}
          {total}
        </span>

        <select
          id="size"
          value={size}
          onChange={(e) => {
            const newSize = parseInt(e.target.value);
            onSizeChange(newSize);
          }}
          className="border border-gray-200 rounded px-1 py-1 text-sm"
        >
          {numbers.map((value) => (
            <option key={value} value={value}>
              {value}
            </option>
          ))}
        </select>
        <span className="text-sm">of {total}</span>
      </div>
      {showArrows && (
        <div className="flex items-center gap-2">
          <button
            onClick={handlePrev}
            disabled={page === 1}
            className={`px-2 py-1 text-sm rounded ${
              page === 1 ? "text-gray-300" : "text-gray-500"
            }`}
          >
            <i className="fa-solid fa-chevron-left"></i>
          </button>
          {getPageNumbers().map((p, index) => (
            <button
              key={index}
              disabled={p === "..."}
              onClick={() => p !== "..." && onPageChange(p)}
              className={`px-2 py-1 hover:bg-gray-300 rounded text-sm ${
                p === page
                  ? "bg-blue-500 text-white"
                  : p === "..."
                  ? "text-gray-400 cursor-default"
                  : "text-gray-700 hover:bg-gray-200"
              }`}
            >
              {p}
            </button>
          ))}
          <button
            onClick={handleNext}
            disabled={page === totalPages}
            className={`px-2 py-1 text-sm rounded ${
              page === totalPages ? "text-gray-300" : "text-blue-500"
            }`}
          >
            <i className="fa-solid fa-chevron-right"></i>
          </button>
        </div>
      )}
    </div>
  );
};
export default Pagination;
