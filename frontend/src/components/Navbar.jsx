import { NavLink, useNavigate } from 'react-router-dom'
import { useAuth } from '../AuthContext.jsx'

const LINKS = {
  user: [
    { to: '/orders', label: 'My orders', end: true },
    { to: '/orders/new', label: 'Create order' },
  ],
  courier: [{ to: '/courier', label: 'Assigned orders' }],
  admin: [
    { to: '/admin/orders', label: 'Manage orders' },
    { to: '/admin/assignments', label: 'Courier assignments' },
  ],
}

export default function Navbar() {
  const { user, logout } = useAuth()
  const navigate = useNavigate()

  function handleLogout() {
    logout()
    navigate('/login')
  }

  return (
    <header className="navbar">
      <div className="navbar-inner">
        <span className="brand">Bosta Lite</span>
        {user ? (
          <nav aria-label="Main">
            {LINKS[user.role].map((l) => (
              <NavLink key={l.to} to={l.to} end={l.end}>
                {l.label}
              </NavLink>
            ))}
            <span className="muted nav-user">
              {user.name} ({user.role})
            </span>
            <button type="button" className="btn btn-secondary" onClick={handleLogout}>
              Log out
            </button>
          </nav>
        ) : (
          <nav aria-label="Main">
            <NavLink to="/login">Log in</NavLink>
            <NavLink to="/register">Register</NavLink>
          </nav>
        )}
      </div>
    </header>
  )
}
