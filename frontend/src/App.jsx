import { Navigate, Route, Routes } from 'react-router-dom'
import { HOME_BY_ROLE, useAuth } from './AuthContext.jsx'
import Navbar from './components/Navbar.jsx'
import ProtectedRoute from './components/ProtectedRoute.jsx'
import Login from './pages/Login.jsx'
import Register from './pages/Register.jsx'
import CreateOrder from './pages/CreateOrder.jsx'
import MyOrders from './pages/MyOrders.jsx'
import OrderDetails from './pages/OrderDetails.jsx'
import AssignedOrders from './pages/AssignedOrders.jsx'
import ManageOrders from './pages/ManageOrders.jsx'
import Assignments from './pages/Assignments.jsx'

function Home() {
  const { user, loading } = useAuth()
  if (loading) return <p className="muted">Loading…</p>
  return <Navigate to={user ? HOME_BY_ROLE[user.role] : '/login'} replace />
}

export default function App() {
  return (
    <>
      <Navbar />
      <main className="container">
        <Routes>
          <Route path="/" element={<Home />} />
          <Route path="/login" element={<Login />} />
          <Route path="/register" element={<Register />} />

          <Route path="/orders" element={<ProtectedRoute roles={['user']}><MyOrders /></ProtectedRoute>} />
          <Route path="/orders/new" element={<ProtectedRoute roles={['user']}><CreateOrder /></ProtectedRoute>} />
          <Route path="/orders/:id" element={<ProtectedRoute><OrderDetails /></ProtectedRoute>} />

          <Route path="/courier" element={<ProtectedRoute roles={['courier']}><AssignedOrders /></ProtectedRoute>} />

          <Route path="/admin/orders" element={<ProtectedRoute roles={['admin']}><ManageOrders /></ProtectedRoute>} />
          <Route
            path="/admin/assignments"
            element={<ProtectedRoute roles={['admin']}><Assignments /></ProtectedRoute>}
          />

          <Route path="*" element={<Home />} />
        </Routes>
      </main>
    </>
  )
}
