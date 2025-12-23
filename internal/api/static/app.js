const e = React.createElement;

function App() {
  const [pending, setPending] = React.useState([]);
  const [contacted, setContacted] = React.useState([]);
  const [jobs, setJobs] = React.useState([]);
  const [events, setEvents] = React.useState([]);
  const [loading, setLoading] = React.useState(false);
  const [token, setToken] = React.useState(localStorage.getItem('ADMIN_TOKEN') || '');
  const [username, setUsername] = React.useState('');
  const [password, setPassword] = React.useState('');

  React.useEffect(() => {
    load();
    const es = connectSSE(token);
    return () => es && es.close();
  }, []);

  React.useEffect(() => {
    // reopen SSE when token changes
    const es = connectSSE(token);
    return () => es && es.close();
  }, [token]);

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
      const j = await fetch('/api/jobs', { headers: authHeaders() }).then(r => r.json());
      setPending(p);
      setContacted(c);
      setJobs(j);
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  }

  async function login() {
    try {
      const res = await fetch('/api/login', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ username, password }) });
      if (res.status !== 200) {
        alert('login failed: ' + res.status);
        return;
      }
      const js = await res.json();
      setToken(js.token);
      localStorage.setItem('ADMIN_TOKEN', js.token);
      setUsername(''); setPassword('');
      load();
    } catch (err) {
      console.error(err);
      alert('login failed');
    }
  }

  async function connect(url) {
    try {
      const res = await fetch('/api/connect', { method: 'POST', headers: authHeaders(), body: JSON.stringify({ url }) });
      if (res.status === 202) {
        const js = await res.json();
        alert('Profile queued, job: ' + js.job_id);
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

  function connectSSE(tokenParam) {
    // EventSource cannot send headers, so pass token as query param when present
    const url = tokenParam ? '/api/events?token=' + encodeURIComponent(tokenParam) : '/api/events';
    const es = new EventSource(url);
    es.onmessage = e => {
      try {
        const data = JSON.parse(e.data);
        setEvents(prev => [data].concat(prev).slice(0, 200));
        // Update jobs list when job info is included
        if (data.job && data.job.id) {
          setJobs(prev => {
            const found = prev.findIndex(j => j.id === data.job.id);
            if (found >= 0) {
              const copy = [...prev]; copy[found] = data.job; return copy;
            }
            return [data.job].concat(prev);
          });
          // refresh profiles on success
          if (data.type === 'success' || data.type === 'failed') load();
        }
      } catch (err) {
        console.error('invalid SSE', err, e.data);
      }
    };
    es.onerror = err => console.error('SSE error', err);
    return es;
  }

  return e('div', { className: 'container' },
    e('h1', null, 'LinkedIn Bot UI'),
    e('div', { className: 'controls' },
      e('div', null,
        e('input', { placeholder: 'username', value: username, onChange: (e) => setUsername(e.target.value) }),
        e('input', { placeholder: 'password', type: 'password', value: password, onChange: (e) => setPassword(e.target.value) }),
        e('button', { onClick: login }, 'Login')
      ),
      e('label', null, 'Token:'),
      e('input', { value: token, onChange: (e) => { setToken(e.target.value); localStorage.setItem('ADMIN_TOKEN', e.target.value); } }),
      e('button', { onClick: load }, 'Refresh')
    ),
    loading ? e('p', null, 'Loading...') : null,

    e('div', { className: 'panel' },
      e('h2', null, 'Jobs'),
      jobs.length === 0 ? e('p', null, 'No jobs yet') : null,
      e('ul', null, jobs.map(j => e('li', { key: j.id },
        e('strong', null, j.id), ' ', j.status, j.error ? ' - ' + j.error : ''
      )))
    ),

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
    ),
    e('div', { className: 'panel' },
      e('h2', null, 'Events'),
      e('ul', null, events.map((ev, idx) => e('li', { key: idx }, JSON.stringify(ev))))
    )
  );
}

ReactDOM.createRoot(document.getElementById('root')).render(e(App));