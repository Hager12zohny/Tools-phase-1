import { useState } from 'react'
import { Link } from 'react-router-dom'
import { api } from '../api.js'
import useLoader from '../useLoader.js'
import { formatMoney, STATUS_LABELS, TIME_SLOTS } from '../format.js'
import StatusBadge from '../components/StatusBadge.jsx'
import Alert from '../components/Alert.jsx'

const NEXT_STATUS = {
  accepted: 'picked_up',
  picked_up: 'in_transit',
  in_transit: 'delivered',
}

export default function AssignedOrders() {
  const { data: orders, error, loading, reload } = useLoader('/courier/orders')
  const [busyId, setBusyId] = useState(null)
  const [actionError, setActionError] = useState('')

  async function act(order, path, method = 'POST', body) {
    setBusyId(order.id)
    setActionError('')
    try {
      await api(`/courier/orders/${order.id}/${path}`, { method, body })
      await reload()
    } catch (err) {
      setActionError(`Order #${order.id}: ${err.message}`)
    } finally {
      setBusyId(null)
    }
  }

  function actions(o) {
    const busy = busyId === o.id
    if (o.status === 'assigned') {
      return (
        <div className="actions">
          <button type="button" className="btn" disabled={busy} onClick={() => act(o, 'accept')}>Accept</button>
          <button type="button" className="btn btn-secondary" disabled={busy}
            onClick={() => window.confirm(`Decline order #${o.id}?`) && act(o, 'decline')}>
            Decline
          </button>
        </div>
      )
    }
    const next = NEXT_STATUS[o.status]
    if (next) {
      return (
        <button type="button" className="btn" disabled={busy}
          onClick={() => act(o, 'status', 'PATCH', { status: next })}>
          Mark {STATUS_LABELS[next].toLowerCase()}
        </button>
      )
    }
    return <span className="muted">—</span>
  }

  return (
    <section>
      <h1>Assigned orders</h1>
      <Alert>{error}</Alert>
      <Alert>{actionError}</Alert>
      {loading && !orders && <p className="muted">Loading orders…</p>}
      {orders && orders.length === 0 && <p className="muted">No orders are assigned to you right now.</p>}
      {orders && orders.length > 0 && (
        <div className="table-wrap">
          <table>
            <thead>
              <tr>
                <th>#</th>
                <th>Pickup</th>
                <th>Drop-off</th>
                <th>Recipient</th>
                <th>Delivery</th>
                <th>Collect</th>
                <th>Status</th>
                <th>Action</th>
              </tr>
            </thead>
            <tbody>
              {orders.map((o) => (
                <tr key={o.id}>
                  <td><Link to={`/orders/${o.id}`}>{o.id}</Link></td>
                  <td className="truncate">{o.pickup_address}</td>
                  <td className="truncate">{o.dropoff_address}</td>
                  <td>{o.recipient_name}<br /><a href={`tel:${o.recipient_phone}`}>{o.recipient_phone}</a></td>
                  <td>{o.delivery_date}<br /><span className="muted">{TIME_SLOTS[o.delivery_time_slot]}</span></td>
                  <td>{formatMoney(o.delivery_fee)}</td>
                  <td><StatusBadge status={o.status} /></td>
                  <td>{actions(o)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}
