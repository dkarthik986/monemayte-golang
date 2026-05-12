export default function AccessDenied() {
  return (
    <div className="min-h-screen flex flex-col items-center justify-center bg-gray-100 px-4">
      <div className="bg-white rounded-2xl shadow-lg p-10 text-center max-w-md w-full">
          <h1 className="text-3xl font-bold text-center text-blue-500 mb-4">
          Money Mate
        </h1>
        <h1 className="text-6xl font-bold text-red-600 mb-4">403</h1> 
        <p className="text-gray-600 mb-8">
          You do not have permission to access this page. Please login to continue.
        </p>
        <a
          href="/"
          className="inline-block bg-blue-600 hover:bg-blue-700 text-white font-semibold py-3 px-6 rounded-lg transition-colors"
        >
          Go to Login
        </a>
      </div>
    </div>
  );
}

