const e = React.createElement;

function App() {
  const [pending, setPending] = React.useState([]);
  const [contacted, setContacted] = React.useState([]);
  const [loading, setLoading] = React.useState(false);
  const [token, setToken] = React.useState(localStorage.getItem('ADMIN_TOKEN') || '');

  React.useEffect(() => {
    load();
  }, []);

  function authHeaders() {
    const h = { 'Content-Type': 'application/json' };
    if (token) h['Authorization'] = 'Bearer ' + token;
    return h;
  }

  async function load() {
    setLoading(true);
    try {
      const p = await fetch('/api/pending', { headers: authHeaders() }).then(r => r.json());
      const c = await fetch('/api/contacted', { headers: authHeaders() }).then(r => r.json());
      setPending(p);
      setContacted(c);
    } catch (err) {
      console.error(err);
      alert('Failed to load data; check console.');
    } finally {
      setLoading(false);
    }
  }

  async function connect(url) {
    try {
      const res = await fetch('/api/connect', { method: 'POST', headers: authHeaders(), body: JSON.stringify({ url }) });
      if (res.status === 202) {
        alert('Profile queued');
        load();
      } else {
        const text = await res.text();
        alert('Error: ' + res.status + '\n' + text);
      }
    } catch (err) {
      console.error(err);
      alert('Request failed');
    }
  }

  return e('div', { className: 'container' },
    e('h1', null, 'LinkedIn Bot UI'),
    e('div', { className: 'controls' },
      e('label', null, 'Admin token:'),
      e('input', { value: token, onChange: (e) => { setToken(e.target.value); localStorage.setItem('ADMIN_TOKEN', e.target.value); } }),
      e('button', { onClick: load }, 'Refresh')
    ),
    loading ? e('p', null, 'Loading...') : null,
    e('div', { className: 'panel' },
      e('h2', null, 'Pending'),
      pending.length === 0 ? e('p', null, 'No pending profiles') : null,
      e('ul', null, pending.map(p => e('li', { key: p.url },
        e('a', { href: p.url, target: '_blank' }, p.name),
        ' ', e('button', { onClick: () => connect(p.url) }, 'Connect')
      )))
    ),
    e('div', { className: 'panel' },
      e('h2', null, 'Contacted'),
      contacted.length === 0 ? e('p', null, 'No contacted profiles') : null,
      e('ul', null, contacted.map(p => e('li', { key: p.url }, e('a', { href: p.url, target: '_blank' }, p.name))))
    )
  );
}

ReactDOM.createRoot(document.getElementById('root')).render(e(App));