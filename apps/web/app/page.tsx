const capabilities = [
  { number: "01", title: "Supplier intelligence", description: "Maintain supplier profiles, contacts, compliance records and verification status in one controlled workspace." },
  { number: "02", title: "Purchase requests", description: "Give every request an owner, a clear business purpose, line items and a traceable status." },
  { number: "03", title: "Approval control", description: "Create accountable decision paths with role-based permissions and a reliable audit trail." },
  { number: "04", title: "Budget visibility", description: "Connect purchasing decisions to budget availability before commitments are made." },
];

function Brand({ light = false }: { light?: boolean }) {
  return (
    <a className={`pro-brand ${light ? "pro-brand-light" : ""}`} href="/" aria-label="ProcuraOS home">
      <span className="pro-brand-symbol" aria-hidden="true">
        <svg viewBox="0 0 40 40" fill="none"><path d="M8 31V9h13.2c6.1 0 10 3.2 10 8.3s-3.9 8.3-10 8.3H16" stroke="currentColor" strokeWidth="4" strokeLinecap="round" strokeLinejoin="round"/><path d="M22 25l9 7" stroke="currentColor" strokeWidth="4" strokeLinecap="round"/></svg>
      </span>
      <span className="pro-brand-word">procura<span>OS</span></span>
    </a>
  );
}

function WorkspacePreview() {
  return (
    <div className="preview-frame" aria-label="Illustrative ProcuraOS workspace preview">
      <div className="preview-windowbar"><span/><span/><span/><small>PROCURAOS / WORKSPACE</small></div>
      <div className="preview-app">
        <aside className="preview-sidebar">
          <div className="preview-mini-brand"><i>P</i><b>procuraOS</b></div>
          <span className="preview-nav-active">Overview</span><span>Requests</span><span>Suppliers</span><span>Approvals</span><span>Budgets</span><span>Purchase orders</span>
          <div className="preview-side-foot">COMMUNITY EDITION</div>
        </aside>
        <div className="preview-main">
          <div className="preview-top"><span>Workspace / Overview</span><i>TC</i></div>
          <div className="preview-welcome"><div><small>MONDAY, 22 DECEMBER</small><h3>Good morning.</h3><p>Your procurement activity at a glance.</p></div><span className="preview-chip">● LIVE WORKSPACE</span></div>
          <div className="preview-stats">
            <div><small>OPEN REQUESTS</small><b>12</b><em>Across your organization</em></div>
            <div><small>PENDING APPROVAL</small><b>04</b><em>Awaiting a decision</em></div>
            <div><small>ACTIVE SUPPLIERS</small><b>28</b><em>Verified records</em></div>
          </div>
          <div className="preview-table">
            <div className="preview-table-head"><b>Recent purchase requests</b><span>View all →</span></div>
            <div className="preview-row"><i className="preview-doc"/> <span><b>Office equipment</b><small>PR-2026-014 · Operations</small></span><em>In review</em></div>
            <div className="preview-row"><i className="preview-doc"/> <span><b>Network maintenance</b><small>PR-2026-013 · IT</small></span><em className="preview-approved">Approved</em></div>
            <div className="preview-row"><i className="preview-doc"/> <span><b>Field supplies</b><small>PR-2026-012 · Programs</small></span><em>Submitted</em></div>
          </div>
        </div>
      </div>
      <div className="preview-float"><span className="preview-float-icon">✓</span><span><b>Every decision, traceable</b><small>Built-in accountability</small></span></div>
    </div>
  );
}

export default function Home() {
  return (
    <main className="pro-site">
      <header className="pro-header">
        <div className="pro-container pro-nav"><Brand/><nav aria-label="Main navigation"><a href="#platform">Platform</a><a href="#capabilities">Capabilities</a><a href="https://github.com/Trevorcohen16/procuraos" target="_blank" rel="noreferrer">GitHub ↗</a></nav><a className="pro-nav-cta" href="/dashboard">Open workspace <span>→</span></a></div>
      </header>
      <section className="pro-hero" id="platform">
        <div className="pro-container pro-hero-grid">
          <div className="pro-hero-copy">
            <div className="pro-kicker"><span/> PROCUREMENT MANAGEMENT, REBUILT</div>
            <h1>Bring discipline<br/>to every <em>purchase.</em></h1>
            <p className="pro-lede">One accountable workspace for supplier management, purchase requests and the decisions behind every spend.</p>
            <div className="pro-hero-actions"><a className="pro-primary" href="/dashboard">Enter the workspace <span>→</span></a><a className="pro-text-link" href="https://github.com/Trevorcohen16/procuraos" target="_blank" rel="noreferrer">Explore the open-source project ↗</a></div>
            <div className="pro-trust-line"><span>OPEN SOURCE</span><i/> <span>BUILT FOR REAL OPERATIONS</span><i/> <span>API-FIRST ARCHITECTURE</span></div>
          </div>
          <div className="pro-hero-visual"><WorkspacePreview/></div>
        </div>
      </section>
      <section className="pro-proof"><div className="pro-container pro-proof-inner"><div><b>01</b><span>Control the process</span></div><div><b>02</b><span>Protect every decision</span></div><div><b>03</b><span>Know where spend goes</span></div><div><b>04</b><span>Keep a complete record</span></div></div></section>
      <section className="pro-capabilities" id="capabilities"><div className="pro-container"><div className="pro-section-head"><div><div className="pro-kicker">THE PROCUREMENT LIFECYCLE</div><h2>Clarity from request<br/>to final receipt.</h2></div><p>ProcuraOS is being built around the practical controls organizations need to buy responsibly, reduce fragmented work and maintain a reliable record.</p></div><div className="pro-cap-grid">{capabilities.map(item=><article className="pro-cap-card" key={item.number}><span>{item.number}</span><h3>{item.title}</h3><p>{item.description}</p><i>↗</i></article>)}</div></div></section>
      <section className="pro-cta"><div className="pro-container pro-cta-inner"><div><div className="pro-kicker">PROCURAOS COMMUNITY</div><h2>Make procurement<br/>work better.</h2><p>Explore the live workspace or follow development in the open.</p></div><div className="pro-cta-actions"><a className="pro-primary" href="/dashboard">Open workspace <span>→</span></a><a className="pro-outline" href="https://github.com/Trevorcohen16/procuraos" target="_blank" rel="noreferrer">View source on GitHub ↗</a></div></div></section>
      <footer className="pro-footer"><div className="pro-container pro-footer-inner"><Brand/><span>Open-source procurement software for accountable organizations.</span><small>© {new Date().getFullYear()} ProcuraOS Community</small></div></footer>
    </main>
  );
}
