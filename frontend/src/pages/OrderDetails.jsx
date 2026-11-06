import { useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { api } from '../api.js'
import { useAuth } from '../AuthContext.jsx'
import useLoader from '../useLoader.js'
import { formatDateTime, formatMoney, STATUS_LABELS, TIME_SLOTS } from '../format.js'
import StatusBadge from '../components/StatusBadge.jsx'
import Alert from '../components/Alert.jsx'

const CANCELLABLE = ['pending', 'assigned']
const BACK_LINK = {
  user: ['/orders', 'My orders'],
  courier: ['/courier', 'Assigned orders'],
  admin: ['/admin/orders', 'Manage orders'],
}

export default function OrderDetails() {
  const { id } = useParams()
  const { user } = useAuth()
  const { data: order, error, loading, reload } = useLoader(`/orders/${id}`)
  const [actionError, setActionError] = useState('')
  const [cancelling, setCancelling] = useState(false)

  async function handleCancel() {
    if (!window.confirm('Cancel this order?')) return
    setCancelling(true)
    setActionError('')
    try {
      await api(`/orders/${id}/cancel`, { method: 'POST' })
      await reload()
    } catch (err) {
      setActionError(err.message)
    } finally {
      setCancelling(false)
    }
  }

  const [backTo, backLabel] = BACK_LINK[user.role]

  return (
    <section>
      <p><Link to={backTo}>← {backLabel}</Link></p>
      <Alert>{error}</Alert>
      {loading && !order && <p className="muted">Loading order…</p>}
      {order && (
        <>
          <div className="page-head">
            <h1>Order #{order.id} <StatusBadge status={order.status} /></h1>
            {user.role === 'user' && CANCELLABLE.includes(order.status) && (
              <button type="button" className="btn btn-danger" onClick={handleCancel} disabled={cancelling}>
                {cancelling ? 'Cancelling…' : 'Cancel order'}
              </button>
            )}
          </div>
          <Alert>{actionError}</Alert>

          <div className="grid-2">
            <div className="card">
              <h2>Locations</h2>
              <dl>
                <dt>Pickup</dt><dd>{order.pickup_address}</dd>
                <dt>Drop-off</dt><dd>{order.dropoff_address}</dd>
                <dt>Recipient</dt><dd>{order.recipient_name} · {order.recipient_phone}</dd>
              </dl>
            </div>
            <div className="card">
              <h2>Package</h2>
              <dl>
                <dt>Details</dt><dd>{order.package_description}</dd>
                <dt>Weight</dt><dd>{order.package_weight_kg} kg</dd>
                <dt>Delivery fee</dt><dd>{formatMoney(order.delivery_fee)}</dd>
                <dt>Delivery time</dt><dd>{order.delivery_date}, {TIME_SLOTS[order.delivery_time_slot]}</dd>
              </dl>
            </div>
          </div>

          <div className="card">
            <h2>Courier</h2>
            {order.courier ? (
              <dl>
                <dt>Name</dt><dd>{order.courier.name}</dd>
                <dt>Phone</dt><dd><a href={`tel:${order.courier.phone}`}>{order.courier.phone}</a></dd>
              </dl>
            ) : (
              <p className="muted">No courier assigned yet.</p>
            )}
          </div>

          <div className="card">
            <h2>Status history</h2>
            <ol className="timeline">
              {order.history.map((h, i) => (
                <li key={i}>
                  <strong>{STATUS_LABELS[h.status] || h.status}</strong>
                  {h.note && <> — {h.note}</>}
                  <div className="muted small">
                    {formatDateTime(h.created_at)}{h.changed_by_name && ` · by ${h.changed_by_name}`}
                  </div>
                </li>
              ))}
            </ol>
          </div>
        </>
      )}
    </section>
  )
}
