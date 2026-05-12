import { useState } from "react";
import Link from "next/link";
import {
  faBars,
  faChevronDown,
  faChevronUp,
  faGauge,
  faList,
  faMoneyBills ,
  faUsers,
  faWrench,
  faUserTie,
  faBuilding,
  faUserCheck,
} from "@fortawesome/free-solid-svg-icons";
import { FontAwesomeIcon } from "@fortawesome/react-fontawesome";

const Sidebar = ({ isSidebarOpen, role }) => {
  const [showMasterMenu, setShowMasterMenu] = useState(false);
  return (
    <aside
      className={`bg-white shadow-md w-64 p-4 space-y-4 transition-all duration-300 ease-in-out
        ${isSidebarOpen ? "block" : "hidden"} block`}
    >
      <h2 className="text-xl font-bold mb-4 text-blue-500">
        {" "}
        <Link href="/loan-list">MoneyMate</Link>
      </h2>
      <nav className="space-y-2 text-gray-800">
        <Link
          href="/dashboard"
          className="flex items-center gap-2 px-3 py-2 rounded hover:bg-blue-100"
        >
          <FontAwesomeIcon icon={faGauge} /> Dashboard
        </Link>
        <Link
          href="/loan-list"
          className="flex items-center gap-2 px-3 py-2 rounded hover:bg-blue-100"
        >
          <FontAwesomeIcon icon={faList} /> Loan List
        </Link>
          <Link
          href="/moneymanagement"
          className="block px-2 py-1 rounded hover:bg-gray-100"
        >
          <FontAwesomeIcon icon={faMoneyBills} className="mr-2" /> Money
          Management
        </Link>
        {/* This if only only admin */}
        {role === "Admin" &&
        <Link
          href="/user-list"
          className="flex items-center gap-2 px-3 py-2 rounded hover:bg-blue-100"
        >
          <FontAwesomeIcon icon={faUsers} /> User List
        </Link>
}
        <Link
          href="/master/mechanic-list"
          className="block px-2 py-1 rounded hover:bg-gray-100"
        >
          <FontAwesomeIcon icon={faWrench} className="mr-2" /> Mechanic List
        </Link>
        <Link
          href="/master/agent-list"
          className="block px-2 py-1 rounded hover:bg-gray-100"
        >
          <FontAwesomeIcon icon={faUserTie} className="mr-2" /> Agent List
        </Link>
        <Link
          href="/master/showroom-list"
          className="block px-2 py-1 rounded hover:bg-gray-100"
        >
          <FontAwesomeIcon icon={faBuilding} className="mr-2" /> Showroom List
        </Link>
        <Link
          href="/master/consultant-list"
          className="block px-2 py-1 rounded hover:bg-gray-100"
        >
          <FontAwesomeIcon icon={faUserCheck} className="mr-2" /> Consultant
          List
        </Link>
        {/* Master Dropdown */}
        {/* <div>
            <button
              onClick={() => setShowMasterMenu(!showMasterMenu)}
              className="flex justify-between items-center w-full px-3 py-2 rounded hover:bg-blue-100"
            >
              <div className="flex items-center gap-2">
                <FontAwesomeIcon icon={faWrench} />
                <span>Master</span>
              </div>
              <FontAwesomeIcon icon={showMasterMenu ? faChevronUp : faChevronDown} />
            </button>
            {showMasterMenu && (
              <div className="ml-6 mt-2 space-y-1 text-sm">
               
              </div>
            )}
          </div> */}
      </nav>
    </aside>
  );
};

export default Sidebar;
