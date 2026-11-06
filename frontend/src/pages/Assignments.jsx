import { useState } from 'react'
import { Link } from 'react-router-dom'
import { api } from '../api.js'
import useLoader from '../useLoader.js'
import StatusBadge from '../components/StatusBadge.jsx'
import Alert from '../components/Alert.jsx'

export default function Assignments() {
  const { data: orders, error, loading, reload } = useLoader('/admin/assignments')
  const { data: couriers, error: courierError, reload: reloadCouriers } = useLoader('/couriers')
  const [choice, setChoice] = useState({})
  const [busyId, setBusyId] = useState(null)
  const [actionError, setActionError] = useState('')
  const [notice, setNotice] = useState('')

  async function reassign(o) {
    const courierId = Number(choice[o.id])
    if (!courierId) return
    setBusyId(o.id)
    setActionError('')
    setNotice('')
    try {
      const updated = await api(`/admin/assignments/${o.id}`, { method: 'PUT', body: { courier_id: courierId } })
      setNotice(`Order #${o.id} assigned to ${updated.courier_name}.`)
      setChoice({ ...choice, [o.id]: '' })
      await Promise.all([reload(), reloadCouriers()])
    } catch (err) {
      setActionError(`Order #${o.id}: ${err.message}`)
    } finally {
      setBusyId(null)
    }
  }

  return (
    <section>
      <h1>Courier assignments</h1>
      <Alert>{error || courierError}</Alert>
      <Alert>{actionError}</Alert>
      <Alert kind="success">{notice}</Alert>

      {couriers && (
        <div className="card">
          <h2>Couriers</h2>
          {couriers.length === 0 ? (
            <p className="muted">No couriers have registered yet.</p>
          ) : (
            <ul className="chips">
              {couriers.map((c) => (
                <li key={c.id}>{c.name} — {c.active_orders} active</li>
              ))}
            </ul>
          )}
        </div>
      )}

      {loading && !orders && <p className="muted">Loading assignments…</p>}
      {orders && orders.length === 0 && <p className="muted">There are no active orders.</p>}
      {orders && orders.length > 0 && (
        <div className="table-wrap">
          <table>
            <thead>
              <tr>
                <th>#</th>
                <th>Customer</th>
                <th>Drop-off</th>
                <th>Status</th>
                <th>Current courier</th>
                <th>Reassign to</th>
              </tr>
            </thead>
            <tbody>
              {orders.map((o) => (
                <tr key={o.id}>
                  <td><Link to={`/orders/${o.id}`}>{o.id}</Link></td>
                  <td>{o.user_name}</td>
                  <td className="truncate">{o.dropoff_address}</td>
                  <td><StatusBadge status={o.status} /></td>
                  <td>{o.courier_name || <span className="muted">Unassigned</span>}</td>
                  <td>
                    <div className="actions">
                      <label className="sr-only" htmlFor={`courier-${o.id}`}>Courier for order {o.id}</label>
                      <select id={`courier-${o.id}`} value={choice[o.id] || ''}
                        onChange={(e) => setChoice({ ...choice, [o.id]: e.target.value })}>
                        <option value="">Choose courier…</option>
                        {(couriers || [])
                          .filter((c) => c.id !== o.courier_id)
                          .map((c) => <option key={c.id} value={c.id}>{c.name} ({c.active_orders})</option>)}
                      </select>
                      <button type="button" className="btn" disabled={!choice[o.id] || busyId === o.id}
                        onClick={() => reassign(o)}>
                        {o.courier_id ? 'Reassign' : 'Assign'}
                      </button>
                    </div>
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
