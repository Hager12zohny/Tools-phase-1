import { useState } from 'react'
import { Link } from 'react-router-dom'
import { api } from '../api.js'
import useLoader from '../useLoader.js'
import { formatMoney, STATUS_LABELS, STATUSES } from '../format.js'
import StatusBadge from '../components/StatusBadge.jsx'
import Alert from '../components/Alert.jsx'

export default function ManageOrders() {
  const [filter, setFilter] = useState('')
  const { data: orders, error, loading, reload } = useLoader(`/admin/orders${filter ? `?status=${filter}` : ''}`)
  const [busyId, setBusyId] = useState(null)
  const [actionError, setActionError] = useState('')

  async function run(id, fn) {
    setBusyId(id)
    setActionError('')
    try {
      await fn()
      await reload()
    } catch (err) {
      setActionError(`Order #${id}: ${err.message}`)
    } finally {
      setBusyId(null)
    }
  }

  const changeStatus = (o, status) =>
    run(o.id, () => api(`/admin/orders/${o.id}/status`, { method: 'PATCH', body: { status } }))

  const remove = (o) => {
    if (!window.confirm(`Delete order #${o.id}? This cannot be undone.`)) return
    run(o.id, () => api(`/admin/orders/${o.id}`, { method: 'DELETE' }))
  }

  return (
    <section>
      <div className="page-head">
        <h1>Manage orders</h1>
        <div className="field inline">
          <label htmlFor="status-filter">Filter by status</label>
          <select id="status-filter" value={filter} onChange={(e) => setFilter(e.target.value)}>
            <option value="">All statuses</option>
            {STATUSES.map((s) => <option key={s} value={s}>{STATUS_LABELS[s]}</option>)}
          </select>
        </div>
      </div>
      <Alert>{error}</Alert>
      <Alert>{actionError}</Alert>
      {loading && !orders && <p className="muted">Loading orders…</p>}
      {orders && orders.length === 0 && <p className="muted">No orders found.</p>}
      {orders && orders.length > 0 && (
        <div className="table-wrap">
          <table>
            <thead>
              <tr>
                <th>#</th>
                <th>Customer</th>
                <th>Pickup → Drop-off</th>
                <th>Courier</th>
                <th>Fee</th>
                <th>Status</th>
                <th>Update status</th>
                <th><span className="sr-only">Delete</span></th>
              </tr>
            </thead>
            <tbody>
              {orders.map((o) => (
                <tr key={o.id}>
                  <td><Link to={`/orders/${o.id}`}>{o.id}</Link></td>
                  <td>{o.user_name}</td>
                  <td className="truncate">{o.pickup_address} → {o.dropoff_address}</td>
                  <td>{o.courier_name || <span className="muted">Unassigned</span>}</td>
                  <td>{formatMoney(o.delivery_fee)}</td>
                  <td><StatusBadge status={o.status} /></td>
                  <td>
                    <label className="sr-only" htmlFor={`status-${o.id}`}>Status for order {o.id}</label>
                    <select id={`status-${o.id}`} value={o.status} disabled={busyId === o.id}
                      onChange={(e) => changeStatus(o, e.target.value)}>
                      {STATUSES.map((s) => <option key={s} value={s}>{STATUS_LABELS[s]}</option>)}
                    </select>
                  </td>
                  <td>
                    <button type="button" className="btn btn-danger" disabled={busyId === o.id} onClick={() => remove(o)}>
                      Delete
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}
