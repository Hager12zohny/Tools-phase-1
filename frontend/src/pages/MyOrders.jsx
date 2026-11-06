import { Link } from 'react-router-dom'
import useLoader from '../useLoader.js'
import { formatMoney, TIME_SLOTS } from '../format.js'
import StatusBadge from '../components/StatusBadge.jsx'
import Alert from '../components/Alert.jsx'

export default function MyOrders() {
  const { data: orders, error, loading } = useLoader('/orders/mine')

  return (
    <section>
      <div className="page-head">
        <h1>My orders</h1>
        <Link className="btn" to="/orders/new">Create order</Link>
      </div>
      <Alert>{error}</Alert>
      {loading && !orders && <p className="muted">Loading orders…</p>}
      {orders && orders.length === 0 && (
        <p className="muted">You have no orders yet. <Link to="/orders/new">Create your first order</Link>.</p>
      )}
      {orders && orders.length > 0 && (
        <div className="table-wrap">
          <table>
            <thead>
              <tr>
                <th>#</th>
                <th>Recipient</th>
                <th>Drop-off</th>
                <th>Delivery</th>
                <th>Fee</th>
                <th>Status</th>
                <th><span className="sr-only">Actions</span></th>
              </tr>
            </thead>
            <tbody>
              {orders.map((o) => (
                <tr key={o.id}>
                  <td>{o.id}</td>
                  <td>{o.recipient_name}</td>
                  <td className="truncate">{o.dropoff_address}</td>
                  <td>{o.delivery_date}<br /><span className="muted">{TIME_SLOTS[o.delivery_time_slot]}</span></td>
                  <td>{formatMoney(o.delivery_fee)}</td>
                  <td><StatusBadge status={o.status} /></td>
                  <td><Link to={`/orders/${o.id}`}>Details</Link></td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </section>
  )
}
