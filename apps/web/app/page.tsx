const capabilities = [
  {
    number: "01",
    title: "Supplier management",
    description: "Keep supplier profiles, contacts, and verification records in one trusted workspace.",
  },
  {
    number: "02",
    title: "Purchase requests",
    description: "Turn scattered buying requests into structured, trackable requisitions.",
  },
  {
    number: "03",
    title: "Approval workflows",
    description: "Make decision authority, approvals, and accountability visible at every step.",
  },
  {
    number: "04",
    title: "Budget controls",
    description: "Understand allocations and commitments before purchasing decisions are made.",
  },
];

export default function Home() {
  return (
    <main className="shell">
      <nav className="nav">
        <a className="brand" href="/" aria-label="ProcuraOS home">
          <span className="brand-mark">P</span>
          <span>procura<span className="brand-muted">OS</span></span>
        </a>
        <a className="nav-link" href="https://github.com/Trevorcohen16/procuraos">
          View on GitHub <span aria-hidden="true">↗</span>
        </a>
      </nav>

      <section className="hero">
        <div className="eyebrow"><span className="status-dot" /> OPEN-SOURCE PROCUREMENT PLATFORM</div>
        <h1>Every purchase.<br /><span>Under control.</span></h1>
        <p className="hero-copy">
          A clearer way to manage suppliers, purchasing requests, approvals,
          and budgets — built for organizations that value transparency.
        </p>
        <div className="hero-actions">
          <a className="button button-primary" href="https://github.com/Trevorcohen16/procuraos">
            Explore the project <span aria-hidden="true">↗</span>
          </a>
          <a className="button button-secondary" href="https://github.com/Trevorcohen16/procuraos/blob/main/docs/DEVELOPMENT_ROADMAP.md">
            Read the roadmap
          </a>
        </div>
        <div className="hero-note">EARLY DEVELOPMENT · COMMUNITY EDITION</div>
      </section>

      <section className="capabilities" aria-labelledby="capabilities-title">
        <div className="section-heading">
          <div>
            <p className="eyebrow">THE PROCUREMENT WORKSPACE</p>
            <h2 id="capabilities-title">Built around the work that matters.</h2>
          </div>
          <p className="section-copy">
            One connected process, from the first request to an accountable purchasing decision.
          </p>
        </div>
        <div className="capability-grid">
          {capabilities.map((item) => (
            <article className="capability-card" key={item.number}>
              <span className="card-number">{item.number}</span>
              <h3>{item.title}</h3>
              <p>{item.description}</p>
            </article>
          ))}
        </div>
      </section>

      <footer className="footer">
        <span>ProcuraOS <span className="brand-muted">Community</span></span>
        <span>Open source. Built for accountable operations.</span>
      </footer>
    </main>
  );
}
