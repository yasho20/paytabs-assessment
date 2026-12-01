import { useState, useEffect, useCallback } from 'react'

const call = (url, auth, opts = {}) =>
  fetch(url, {
    ...opts,
    headers: { 'Content-Type': 'application/json', Authorization: 'Basic ' + auth },
  })

const fmt = (n) => (n == null ? '-' : Number(n).toFixed(2))

export default function App() {
  const [auth, setAuth] = useState(null) // kept in memory only
  const [me, setMe] = useState(null)

  const login = async (user, pass) => {
    const a = btoa(user + ':' + pass)
    const r = await call('/api/me', a)
    if (!r.ok) return false
    setMe(await r.json())
    setAuth(a)
    return true
  }
  const logout = () => { setAuth(null); setMe(null) }

  if (!me) return <Login onLogin={login} />
  return (
    <div className="wrap">
      <header>
        <h1>Banking POC</h1>
        <div className="who">
          {me.username} ({me.role === 'ADMIN' ? 'Super Admin' : 'Customer'})
          <button className="ghost" onClick={logout}>Log out</button>
        </div>
      </header>
      {me.role === 'ADMIN' ? <Admin auth={auth} /> : <Customer auth={auth} initial={me} />}
    </div>
  )
}

function Login({ onLogin }) {
  const [u, setU] = useState('')
  const [p, setP] = useState('')
  const [err, setErr] = useState('')
  const submit = async (e) => {
    e.preventDefault()
    setErr('')
    if (!(await onLogin(u, p))) setErr('Wrong username or password.')
  }
  return (
    <div className="login">
      <form onSubmit={submit}>
        <h1>Banking POC</h1>
        <label>Username<input value={u} onChange={(e) => setU(e.target.value)} autoFocus /></label>
        <label>Password<input type="password" value={p} onChange={(e) => setP(e.target.value)} /></label>
        {err && <p className="msg bad">{err}</p>}
        <button type="submit">Log in</button>
        <p className="hint">Demo logins: admin / admin123, alice / alice123, bob / bob123</p>
      </form>
    </div>
  )
}

function TxTable({ rows, showOwner }) {
  if (!rows.length) return <p className="empty">No transactions yet.</p>
  return (
    <div className="scroll">
      <table>
        <thead>
          <tr>
            <th>Time</th>{showOwner && <th>Customer</th>}<th>Card</th><th>Type</th>
            <th className="num">Amount</th><th>Status</th><th>Reason</th><th className="num">Balance after</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((t) => (
            <tr key={t.id}>
              <td>{new Date(t.timestamp).toLocaleString()}</td>
              {showOwner && <td>{t.owner || '-'}</td>}
              <td>•••• {t.cardLast4}</td>
              <td>{t.type}</td>
              <td className="num">{fmt(t.amount)}</td>
              <td><span className={'tag ' + (t.status === 'SUCCESS' ? 'ok' : 'bad')}>{t.status}</span></td>
              <td>{t.reason || ''}</td>
              <td className="num">{fmt(t.balanceAfter)}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

function Admin({ auth }) {
  const [rows, setRows] = useState([])
  const load = useCallback(
    () => call('/api/admin/transactions', auth).then((r) => r.json()).then(setRows),
    [auth]
  )
  useEffect(() => { load() }, [load])
  return (
    <section>
      <div className="bar">
        <h2>All transactions ({rows.length})</h2>
        <button className="ghost" onClick={load}>Refresh</button>
      </div>
      <TxTable rows={rows} showOwner />
    </section>
  )
}

function Customer({ auth, initial }) {
  const [data, setData] = useState(initial)
  const [card, setCard] = useState('')
  const [pin, setPin] = useState('')
  const [amount, setAmount] = useState('')
  const [msg, setMsg] = useState(null)

  const load = useCallback(
    () => call('/api/me', auth).then((r) => r.json()).then(setData),
    [auth]
  )

  const topUp = async (e) => {
    e.preventDefault()
    setMsg(null)
    const r = await call('/transaction', auth, {
      method: 'POST',
      body: JSON.stringify({ card_number: card, pin, amount: Number(amount), type: 'topup' }),
    })
    const j = await r.json().catch(() => ({}))
    if (j.status === 'SUCCESS') setMsg({ ok: true, text: `Top-up done. New balance: ${fmt(j.balance)}` })
    else setMsg({ ok: false, text: j.reason || 'Top-up failed.' })
    setPin('')
    load()
  }

  return (
    <>
      <section className="balance">
        <div>
          <span className="label">Balance</span>
          <strong>{fmt(data.balance)}</strong>
        </div>
        <div className="cardno">Card •••• {data.cardLast4 || '----'}</div>
      </section>

      <section>
        <h2>Top up</h2>
        <form className="topup" onSubmit={topUp}>
          <label>Card number<input value={card} onChange={(e) => setCard(e.target.value)} inputMode="numeric" required /></label>
          <label>PIN<input type="password" value={pin} onChange={(e) => setPin(e.target.value)} inputMode="numeric" required /></label>
          <label>Amount<input type="number" min="0.01" step="0.01" value={amount} onChange={(e) => setAmount(e.target.value)} required /></label>
          <button type="submit">Add money</button>
        </form>
        {msg && <p className={'msg ' + (msg.ok ? 'good' : 'bad')}>{msg.text}</p>}
      </section>

      <section>
        <div className="bar">
          <h2>Your transactions</h2>
          <button className="ghost" onClick={load}>Refresh</button>
        </div>
        <TxTable rows={data.transactions || []} />
      </section>
    </>
  )
}
