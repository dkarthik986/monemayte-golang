import SEO from "@/components/seo";
const Dashboard = () => {
  return (
    <>
    
    <SEO
        title="Dashboard "
        description="View your dashboard and manage your data efficiently."
        keywords="dashboard, admin, user panel"
      />
    <div className="dashboard">
      <h1>Dashboard</h1>
      <p>Welcome to your dashboard</p>
    </div>
    </>
  );
}

export default Dashboard;