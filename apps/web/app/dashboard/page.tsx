"use client";

import { useCallback, useEffect, useMemo, useState, type FormEvent } from "react";

type Organization = { id: string; name: string; slug: string; role: string };
type Supplier = {
  id: string;
  name: string;
  registration_number?: string;
  tax_number?: string;
  email?: string;
  phone?: string;
  website?: string;
  status: "pending" | "active" | "suspended" | "rejected";
};
type SupplierContact = { id: string; supplier_id: string; name: string; title?: string; email?: string; phone?: string; is_primary: boolean };
type PurchaseRequest = { id: string; requested_by: string; request_number: number; title: string; description: string; currency_code: string; needed_by?: string; status: "draft" | "submitted" | "cancelled"; created_at: string; items: { id: string; description: string; quantity: string; unit_price_minor: number }[] };
type SupplierDocument = { id: string; supplier_id: string; document_type: string; file_name: string; content_type: string; byte_size: number; sha256: string; status: "pending" | "verified" | "rejected"; verification_note?: string; expires_at?: string; created_at: string };


class APIError extends Error {
  constructor(message: string, readonly status: number) { super(message); }
}

async function api<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(path, {
    ...init,
    credentials: "same-origin",
    cache: "no-store",
    headers: { ...(init?.body ? { "Content-Type": "application/json" } : {}), ...init?.headers },
  });
  if (!response.ok) {
    const body = (await response.text()).trim();
    const isHTML = /<!doctype\\s+html|<html[\\s>]/i.test(body) || response.headers.get("content-type")?.includes("text/html");
    const message = isHTML
      ? response.status === 404
        ? "The API route could not be reached. ProcuraOS is checking its backend connection; please try again shortly."
        : `The server returned an unexpected web page (HTTP ${response.status}). Please try again.`
      : body.slice(0, 500) || `Request failed (${response.status})`;
    throw new APIError(message, response.status);
  }
  if (response.status === 204) return undefined as T;
  return response.json() as Promise<T>;
}

export default function DashboardPage() {
  const [authenticated, setAuthenticated] = useState<boolean | null>(null);
  const [currentUserID, setCurrentUserID] = useState("");
  const [organizations, setOrganizations] = useState<Organization[]>([]);
  const [organizationID, setOrganizationID] = useState("");
  const [suppliers, setSuppliers] = useState<Supplier[]>([]);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [query, setQuery] = useState("");
  const [filter, setFilter] = useState("all");
  const [open, setOpen] = useState(false);
  const [name, setName] = useState("");
  const [email, setEmail] = useState("");
  const [phone, setPhone] = useState("");
  const [website, setWebsite] = useState("");
  const [error, setError] = useState("");
  const [organizationName, setOrganizationName] = useState("");
  const [legalName, setLegalName] = useState("");
  const [countryCode, setCountryCode] = useState("UG");
  const [defaultCurrency, setDefaultCurrency] = useState("UGX");
  const [creatingOrganization, setCreatingOrganization] = useState(false);
  const [selectedSupplier, setSelectedSupplier] = useState<Supplier | null>(null);
  const [contacts, setContacts] = useState<SupplierContact[]>([]);
  const [documents, setDocuments] = useState<SupplierDocument[]>([]);
  const [detailLoading, setDetailLoading] = useState(false);
  const [contactName, setContactName] = useState("");
  const [contactTitle, setContactTitle] = useState("");
  const [contactEmail, setContactEmail] = useState("");
  const [contactPhone, setContactPhone] = useState("");
  const [contactPrimary, setContactPrimary] = useState(false);
  const [savingContact, setSavingContact] = useState(false);
  const [editingContactID, setEditingContactID] = useState("");
  const [detailError, setDetailError] = useState("");
  const [verifyingDocumentID, setVerifyingDocumentID] = useState("");
  const [purchaseRequests, setPurchaseRequests] = useState<PurchaseRequest[]>([]);
  const [requestOpen, setRequestOpen] = useState(false);
  const [requestTitle, setRequestTitle] = useState("");
  const [requestDescription, setRequestDescription] = useState("");
  const [requestNeededBy, setRequestNeededBy] = useState("");
  const [requestItem, setRequestItem] = useState("");
  const [requestQuantity, setRequestQuantity] = useState("1");
  const [requestUnitPrice, setRequestUnitPrice] = useState("0");
  const [requestSaving, setRequestSaving] = useState(false);
  const [cancellingRequestID, setCancellingRequestID] = useState("");


  const loadSuppliers = useCallback(async (orgID: string) => {
    setLoading(true);
    setError("");
    try {
      const result = await api<{ suppliers: Supplier[] }>(`/organizations/${encodeURIComponent(orgID)}/suppliers`);
      setSuppliers(result.suppliers);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Unable to load suppliers.");
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    let active = true;
    async function initialize() {
      try {
        const session = await api<{ user_id: string }>("/auth/me");
        if (!active) return;
        setCurrentUserID(session.user_id);
        if (!active) return;
        setAuthenticated(true);
        const result = await api<{ organizations: Organization[] }>("/organizations");
        if (!active) return;
        setOrganizations(result.organizations);
        if (result.organizations.length === 1) setOrganizationID(result.organizations[0].id);
      } catch (cause) {
        if (!active) return;
        const message = cause instanceof Error ? cause.message : "";
        if (cause instanceof APIError && cause.status === 401) {
          setAuthenticated(false);
          setLoading(false);
        } else {
          setAuthenticated(true);
          setError(message || "Unable to connect to ProcuraOS API.");
          setLoading(false);
        }
      }
    }
    void initialize();
    return () => { active = false; };
  }, []);

  useEffect(() => {
    if (organizationID) void loadSuppliers(organizationID);
    else setSuppliers([]);
  }, [organizationID, loadSuppliers]);

  useEffect(() => {
    if (!organizationID) { setPurchaseRequests([]); return; }
    let active = true;
    api<{ purchase_requests: PurchaseRequest[] }>(`/organizations/${encodeURIComponent(organizationID)}/purchase-requests`)
      .then((result) => { if (active) setPurchaseRequests(result.purchase_requests); })
      .catch((cause) => { if (active) setError(cause instanceof Error ? cause.message : "Unable to load purchase requests."); });
    return () => { active = false; };
  }, [organizationID]);


  useEffect(() => {
    if (!selectedSupplier || !organizationID) return;
    let active = true;
    setDetailLoading(true);
    setDetailError("");
    Promise.all([
      api<{ contacts: SupplierContact[] }>("/organizations/" + encodeURIComponent(organizationID) + "/suppliers/" + encodeURIComponent(selectedSupplier.id) + "/contacts"),
      api<{ documents: SupplierDocument[] }>("/organizations/" + encodeURIComponent(organizationID) + "/suppliers/" + encodeURIComponent(selectedSupplier.id) + "/documents"),
    ]).then(([contactResult, documentResult]) => {
      if (!active) return;
      setContacts(contactResult.contacts);
      setDocuments(documentResult.documents);
    }).catch((cause) => {
      if (active) setDetailError(cause instanceof Error ? cause.message : "Unable to load supplier details.");
    }).finally(() => {
      if (active) setDetailLoading(false);
    });
    return () => { active = false; };
  }, [selectedSupplier, organizationID]);

  async function createSupplierContact(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!selectedSupplier || !organizationID) return;
    setSavingContact(true);
    setDetailError("");
    try {
      const basePath = "/organizations/" + encodeURIComponent(organizationID) + "/suppliers/" + encodeURIComponent(selectedSupplier.id) + "/contacts";
      const saved = await api<SupplierContact>(basePath + (editingContactID ? "/" + encodeURIComponent(editingContactID) : ""), {
        method: editingContactID ? "PATCH" : "POST",
        body: JSON.stringify({ name: contactName.trim(), title: contactTitle.trim(), email: contactEmail.trim(), phone: contactPhone.trim(), is_primary: contactPrimary }),
      });
      setContacts((current) => editingContactID
        ? current.map((item) => item.id === saved.id ? saved : (saved.is_primary ? { ...item, is_primary: false } : item))
        : [...current.filter((item) => !saved.is_primary || !item.is_primary), saved]);
      setEditingContactID("");
      setContactName(""); setContactTitle(""); setContactEmail(""); setContactPhone(""); setContactPrimary(false);
    } catch (cause) {
      setDetailError(cause instanceof Error ? cause.message : "Unable to save contact.");
    } finally {
      setSavingContact(false);
    }
  }

  async function deleteSupplierContact(contactID: string) {
    if (!selectedSupplier || !organizationID || !window.confirm("Delete this supplier contact?")) return;
    setDetailError("");
    try {
      await api<void>("/organizations/" + encodeURIComponent(organizationID) + "/suppliers/" + encodeURIComponent(selectedSupplier.id) + "/contacts/" + encodeURIComponent(contactID), { method: "DELETE" });
      setContacts((current) => current.filter((item) => item.id !== contactID));
    } catch (cause) {
      setDetailError(cause instanceof Error ? cause.message : "Unable to delete contact.");
    }
  }

  async function verifySupplierDocument(documentID: string, status: "verified" | "rejected") {
    if (!selectedSupplier || !organizationID) return;
    const note = status === "rejected" ? window.prompt("Reason for rejection (optional):") : "";
    if (status === "rejected" && note === null) return;
    setVerifyingDocumentID(documentID);
    setDetailError("");
    try {
      await api<void>("/organizations/" + encodeURIComponent(organizationID) + "/suppliers/" + encodeURIComponent(selectedSupplier.id) + "/documents/" + encodeURIComponent(documentID) + "/verification", {
        method: "PATCH", body: JSON.stringify({ status, note: note || "" }),
      });
      setDocuments((current) => current.map((item) => item.id === documentID ? { ...item, status, verification_note: note || "" } : item));
    } catch (cause) {
      setDetailError(cause instanceof Error ? cause.message : "Unable to update document status.");
    } finally {
      setVerifyingDocumentID("");
    }
  }

  const filtered = useMemo(() => suppliers.filter((supplier) => {
    const text = [supplier.name, supplier.email, supplier.phone, supplier.registration_number]
      .filter(Boolean).join(" ").toLowerCase();
    return text.includes(query.toLowerCase()) && (filter === "all" || supplier.status === filter);
  }), [suppliers, query, filter]);

  const selectedOrganization = organizations.find((item) => item.id === organizationID);
  const canManageSuppliers = ["owner", "admin", "procurement_manager", "procurement_officer"].includes(selectedOrganization?.role || "");
  const canVerifySuppliers = ["owner", "admin", "procurement_manager"].includes(selectedOrganization?.role || "");

  async function createSupplier(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!organizationID) return;
    setSaving(true);
    setError("");
    try {
      const created = await api<Supplier>(`/organizations/${encodeURIComponent(organizationID)}/suppliers`, {
        method: "POST",
        body: JSON.stringify({ name: name.trim(), email: email.trim(), phone: phone.trim(), website: website.trim() }),
      });
      setSuppliers((current) => [created, ...current]);
      setName(""); setEmail(""); setPhone(""); setWebsite("");
      setOpen(false);
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Unable to create supplier.");
    } finally {
      setSaving(false);
    }
  }

  async function createPurchaseRequest(event: FormEvent<HTMLFormElement>) {
    event.preventDefault(); if (!organizationID) return; setRequestSaving(true); setError("");
    try { const created = await api<PurchaseRequest>(`/organizations/${encodeURIComponent(organizationID)}/purchase-requests`, { method: "POST", body: JSON.stringify({ title: requestTitle.trim(), description: requestDescription.trim(), currency_code: "UGX", needed_by: requestNeededBy || null, items: [{ description: requestItem.trim(), quantity: requestQuantity, unit_price_minor: Math.round(Number(requestUnitPrice)) }] }) }); setPurchaseRequests((current) => [created, ...current]); setRequestOpen(false); setRequestTitle(""); setRequestDescription(""); setRequestItem(""); setRequestQuantity("1"); setRequestUnitPrice("0"); } catch (cause) { setError(cause instanceof Error ? cause.message : "Unable to create request."); } finally { setRequestSaving(false); }
  }

  async function submitPurchaseRequest(id: string) { try { await api<void>(`/organizations/${encodeURIComponent(organizationID)}/purchase-requests/${encodeURIComponent(id)}/submit`, { method: "POST" }); setPurchaseRequests((current) => current.map((item) => item.id === id ? { ...item, status: "submitted" } : item)); } catch (cause) { setError(cause instanceof Error ? cause.message : "Unable to submit request."); } }

  async function cancelPurchaseRequest(id: string) {
    if (!organizationID || !window.confirm("Cancel this purchase request? This action cannot be undone.")) return;
    setCancellingRequestID(id);
    setError("");
    try {
      await api<void>(`/organizations/${encodeURIComponent(organizationID)}/purchase-requests/${encodeURIComponent(id)}/cancel`, { method: "POST" });
      setPurchaseRequests((current) => current.map((item) => item.id === id ? { ...item, status: "cancelled" } : item));
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Unable to cancel request.");
    } finally {
      setCancellingRequestID("");
    }
  }

  async function createOrganization(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setCreatingOrganization(true);
    setError("");
    try {
      const created = await api<Organization>("/organizations", {
        method: "POST",
        body: JSON.stringify({
          name: organizationName.trim(),
          legal_name: legalName.trim(),
          country_code: countryCode.trim().toUpperCase(),
          default_currency: defaultCurrency.trim().toUpperCase(),
        }),
      });
      setOrganizations((current) => [...current, created]);
      setOrganizationID(created.id);
      setOrganizationName("");
      setLegalName("");
    } catch (cause) {
      setError(cause instanceof Error ? cause.message : "Unable to create organization.");
    } finally {
      setCreatingOrganization(false);
    }
  }

  async function logout() {
    try { await api<void>("/auth/logout", { method: "POST" }); }
    finally { window.location.assign("/"); }
  }

  if (authenticated === false) {
    return <main className="auth-gate"><a className="brand" href="/"><span className="brand-mark">P</span><span>procura<span className="brand-muted">OS</span></span></a><section className="auth-card"><p className="eyebrow">YOUR PROCUREMENT WORKSPACE</p><h1>Sign in to continue.</h1><p>Access your organization’s supplier directory and procurement workspace securely.</p><a className="button button-primary" href="/auth/login">Continue with your organization sign-in <span>→</span></a><a className="auth-back" href="/">Back to ProcuraOS</a></section></main>;
  }

  return <main className="workspace">
    <aside className="sidebar">
      <a className="brand sidebar-brand" href="/"><span className="brand-mark">P</span><span>procura<span className="brand-muted">OS</span></span></a>
      <p className="sidebar-label">WORKSPACE</p>
      <a className="side-link side-link-active" href="/dashboard">▦　Overview</a>
      <a className="side-link" href="#suppliers">♧　Suppliers <span className="side-count">{suppliers.length}</span></a>
      <a className="side-link" href="#purchase-requests">⇧　Purchase requests <span className="side-count">{purchaseRequests.length}</span></a>
      <span className="side-link side-disabled">✓　Approvals <small>Next</small></span>
      <span className="side-link side-disabled">▤　Purchase orders <small>Next</small></span>
      <div className="sidebar-bottom"><span className="avatar">{selectedOrganization?.name.slice(0, 1) || "P"}</span><div><strong>{selectedOrganization?.name || "Organization workspace"}</strong><span>{selectedOrganization?.role || "ProcuraOS Community"}</span></div></div>
    </aside>
    <section className="workspace-main">
      <header className="workspace-topbar"><span>Workspace　/　Overview</span><div>{organizations.length > 1 && <select className="org-select" aria-label="Select organization" value={organizationID} onChange={(event) => setOrganizationID(event.target.value)}><option value="">Choose organization</option>{organizations.map((org) => <option key={org.id} value={org.id}>{org.name}</option>)}</select>}<button className="topbar-logout" onClick={logout}>Sign out</button></div></header>
      <div className="dashboard-content">
        <div className="dashboard-heading"><div><p className="eyebrow">PROCUREMENT OVERVIEW</p><h1>{selectedOrganization ? selectedOrganization.name : "Your workspace"}</h1><p>Manage suppliers and keep your procurement records organized.</p></div>{organizationID && <button className="button button-primary" onClick={() => { setOpen(true); setError(""); }}>＋ Add supplier</button>}</div>
        {error && <div className="error-banner" role="alert">{error}</div>}
        {authenticated === null || loading ? <div className="loading-panel"><span className="loading-spinner" />Loading your workspace…</div> : !organizations.length ? <section className="empty-workspace organization-onboarding">
            <p className="eyebrow">GET STARTED</p>
            <h2>Create your organization</h2>
            <p>Set up your company or NGO workspace. You will become its first owner and can invite your team afterward.</p>
            <form className="onboarding-form" onSubmit={createOrganization}>
              <label>Organization name<input required maxLength={120} value={organizationName} onChange={(event) => setOrganizationName(event.target.value)} placeholder="e.g. Acme Foundation" /></label>
              <label>Legal name <span>Optional</span><input maxLength={160} value={legalName} onChange={(event) => setLegalName(event.target.value)} placeholder="Registered legal entity name" /></label>
              <div className="onboarding-fields">
                <label>Country code<input required minLength={2} maxLength={2} value={countryCode} onChange={(event) => setCountryCode(event.target.value.toUpperCase())} /></label>
                <label>Default currency<input required minLength={3} maxLength={3} value={defaultCurrency} onChange={(event) => setDefaultCurrency(event.target.value.toUpperCase())} /></label>
              </div>
              <button className="button button-primary" type="submit" disabled={creatingOrganization}>{creatingOrganization ? "Creating workspace…" : "Create workspace"}</button>
            </form>
          </section> : !organizationID ? <section className="empty-workspace"><h2>Select an organization</h2><p>Choose an organization from the top bar to open its procurement workspace.</p></section> : <>
          <div className="metric-grid"><article className="metric-card"><span>Total suppliers</span><strong>{suppliers.length.toString().padStart(2, "0")}</strong><small>In this organization</small></article><article className="metric-card"><span>Active suppliers</span><strong>{suppliers.filter((item) => item.status === "active").length.toString().padStart(2, "0")}</strong><small>Available for procurement</small></article><article className="metric-card"><span>Pending review</span><strong>{suppliers.filter((item) => item.status === "pending").length.toString().padStart(2, "0")}</strong><small>Awaiting verification</small></article><article className="metric-card"><span>Purchase requests</span><strong>{purchaseRequests.length.toString().padStart(2, "0")}</strong><small>{purchaseRequests.filter((item) => item.status === "submitted").length} submitted</small></article></div>
          <section className="panel supplier-panel request-panel" id="purchase-requests"><div className="panel-heading"><div><h2>Purchase requests</h2><p>Create and track organization purchasing needs.</p></div><button className="button button-primary" onClick={() => setRequestOpen(true)}>＋ New request</button></div><div className="request-list">{purchaseRequests.length ? purchaseRequests.map((item) => <article className="request-row" key={item.id}><div><strong>PR-{String(item.request_number).padStart(5, "0")} · {item.title}</strong><span>{item.items.length} line item(s) · {item.currency_code} · {new Date(item.created_at).toLocaleDateString()}</span></div><div><span className={"status-badge status-" + item.status}>{item.status}</span>{item.status === "draft" && <button className="request-submit" onClick={() => void submitPurchaseRequest(item.id)}>Submit for approval</button>}{(item.status === "draft" || item.status === "submitted") && item.requested_by === currentUserID && <button className="request-cancel" disabled={cancellingRequestID === item.id} onClick={() => void cancelPurchaseRequest(item.id)}>{cancellingRequestID === item.id ? "Cancelling…" : "Cancel request"}</button>}</div></article>) : <p className="detail-empty request-empty">No purchase requests yet. Create the first request to start tracking procurement.</p>}</div></section><section className="panel supplier-panel" id="suppliers"><div className="panel-heading"><div><h2>Supplier directory</h2><p>Live supplier records from your organization database.</p></div><span>{suppliers.length} records</span></div><div className="table-toolbar"><label className="search-box">⌕ <input value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Search suppliers, email, phone…" aria-label="Search suppliers" /></label><select value={filter} onChange={(event) => setFilter(event.target.value)} aria-label="Filter supplier status"><option value="all">All statuses</option><option value="active">Active</option><option value="pending">Pending</option><option value="suspended">Suspended</option><option value="rejected">Rejected</option></select></div><div className="supplier-table-wrap"><table className="supplier-table"><thead><tr><th>SUPPLIER</th><th>REGISTRATION NUMBER</th><th>EMAIL</th><th>PHONE</th><th>STATUS</th></tr></thead><tbody>{filtered.map((item) => <tr key={item.id}><td><button className="supplier-name-button" onClick={() => { setSelectedSupplier(item); setContacts([]); setDocuments([]); setDetailError(""); }}><strong>{item.name}</strong>{item.website && <span>{item.website}</span>}</button></td><td>{item.registration_number || "—"}</td><td>{item.email || "—"}</td><td>{item.phone || "—"}</td><td><span className={`status-badge status-${item.status}`}>{item.status}</span></td></tr>)}{!filtered.length && <tr><td colSpan={5} className="empty-state">{loading ? "Loading suppliers…" : "No suppliers match this view. Add your first supplier to get started."}</td></tr>}</tbody></table></div><div className="panel-footer">Showing {filtered.length} of {suppliers.length} suppliers <span>Live organization data</span></div></section>
        </>}
        <p className="prototype-disclaimer">ProcuraOS Community · Organization-scoped access · Changes are saved to your database.</p>
      </div>
    </section>
    {requestOpen && <div className="modal-backdrop" onMouseDown={(event) => { if (event.target === event.currentTarget) setRequestOpen(false); }}><section className="modal-card" role="dialog" aria-modal="true" aria-labelledby="request-title"><div className="modal-heading"><div><p className="eyebrow">PROCUREMENT</p><h2 id="request-title">New purchase request</h2><p>Capture what your organization needs to purchase.</p></div><button className="modal-close" onClick={() => setRequestOpen(false)} aria-label="Close">×</button></div><form onSubmit={createPurchaseRequest}><label className="field-label">Request title<input required minLength={3} maxLength={200} value={requestTitle} onChange={(event) => setRequestTitle(event.target.value)} placeholder="e.g. Office laptops" /></label><label className="field-label">Description<textarea maxLength={5000} value={requestDescription} onChange={(event) => setRequestDescription(event.target.value)} placeholder="Why is this purchase needed?" /></label><label className="field-label">Needed by<input type="date" value={requestNeededBy} onChange={(event) => setRequestNeededBy(event.target.value)} /></label><label className="field-label">Item description<input required maxLength={500} value={requestItem} onChange={(event) => setRequestItem(event.target.value)} placeholder="e.g. Business laptop" /></label><div className="onboarding-fields"><label className="field-label">Quantity<input required type="number" min="0.001" step="0.001" value={requestQuantity} onChange={(event) => setRequestQuantity(event.target.value)} /></label><label className="field-label">Unit price (UGX)<input required type="number" min="0" step="1" value={requestUnitPrice} onChange={(event) => setRequestUnitPrice(event.target.value)} /></label></div><p className="request-note">This creates a draft request. Submit it when the details are ready; approval routing will be added in the next workflow phase.</p><div className="modal-actions"><button type="button" className="button button-secondary" onClick={() => setRequestOpen(false)}>Cancel</button><button type="submit" className="button button-primary" disabled={requestSaving}>{requestSaving ? "Saving…" : "Save request"}</button></div></form></section></div>}

    {open && <div className="modal-backdrop" onMouseDown={(event) => { if (event.target === event.currentTarget) setOpen(false); }}><section className="modal-card" role="dialog" aria-modal="true" aria-labelledby="supplier-title"><div className="modal-heading"><div><p className="eyebrow">SUPPLIER DIRECTORY</p><h2 id="supplier-title">Add a supplier</h2><p>Create a supplier record in {selectedOrganization?.name}.</p></div><button className="modal-close" onClick={() => setOpen(false)} aria-label="Close">×</button></div><form onSubmit={createSupplier}><label className="field-label">Supplier name<input required autoFocus maxLength={200} value={name} onChange={(event) => setName(event.target.value)} placeholder="e.g. Acme Supplies Ltd" /></label><label className="field-label">Business email<input type="email" maxLength={254} value={email} onChange={(event) => setEmail(event.target.value)} placeholder="accounts@example.com" /></label><label className="field-label">Phone number<input maxLength={50} value={phone} onChange={(event) => setPhone(event.target.value)} placeholder="+256…" /></label><label className="field-label">Website<input type="url" maxLength={2048} value={website} onChange={(event) => setWebsite(event.target.value)} placeholder="https://example.com" /></label><div className="modal-actions"><button type="button" className="button button-secondary" onClick={() => setOpen(false)}>Cancel</button><button type="submit" className="button button-primary" disabled={saving}>{saving ? "Saving…" : "Save supplier"}</button></div></form></section></div>}

    {selectedSupplier && <div className="modal-backdrop detail-backdrop" onMouseDown={(event) => { if (event.target === event.currentTarget) setSelectedSupplier(null); }}>
      <section className="supplier-detail-card" role="dialog" aria-modal="true" aria-labelledby="supplier-detail-title">
        <header className="supplier-detail-header">
          <div><p className="eyebrow">SUPPLIER PROFILE</p><h2 id="supplier-detail-title">{selectedSupplier.name}</h2><span className={"status-badge status-" + selectedSupplier.status}>{selectedSupplier.status}</span></div>
          <button className="modal-close" onClick={() => setSelectedSupplier(null)} aria-label="Close supplier details">×</button>
        </header>
        {detailError && <div className="error-banner" role="alert">{detailError}</div>}
        {detailLoading ? <div className="loading-panel"><span className="loading-spinner" />Loading supplier details…</div> : <>
          <div className="supplier-profile-grid">
            <div><span>Business email</span><strong>{selectedSupplier.email || "Not provided"}</strong></div>
            <div><span>Phone</span><strong>{selectedSupplier.phone || "Not provided"}</strong></div>
            <div><span>Website</span><strong>{selectedSupplier.website || "Not provided"}</strong></div>
            <div><span>Registration number</span><strong>{selectedSupplier.registration_number || "Not provided"}</strong></div>
            <div><span>Tax number</span><strong>{selectedSupplier.tax_number || "Not provided"}</strong></div>
          </div>
          <section className="detail-section">
            <div className="detail-section-heading"><div><h3>Contact people</h3><p>Manage the supplier’s points of contact.</p></div><span>{contacts.length}</span></div>
            {contacts.length ? <div className="contact-list">{contacts.map((contact) => <article className="contact-row" key={contact.id}><div><strong>{contact.name} {contact.is_primary && <em>Primary</em>}</strong><span>{contact.title || "Contact"}{contact.email ? " · " + contact.email : ""}{contact.phone ? " · " + contact.phone : ""}</span></div><div className="contact-row-actions">{canManageSuppliers && <><button onClick={() => { setEditingContactID(contact.id); setContactName(contact.name); setContactTitle(contact.title || ""); setContactEmail(contact.email || ""); setContactPhone(contact.phone || ""); setContactPrimary(contact.is_primary); }}>Edit</button><button className="text-danger" onClick={() => void deleteSupplierContact(contact.id)}>Remove</button></>}</div></article>)}</div> : <p className="detail-empty">No contact people have been added yet.</p>}
            {canManageSuppliers && <form className="contact-form" onSubmit={createSupplierContact}>
              <h4>{editingContactID ? "Edit contact" : "Add contact"}</h4>
              <div className="contact-form-grid"><label>Name<input required maxLength={200} value={contactName} onChange={(event) => setContactName(event.target.value)} placeholder="Full name" /></label><label>Job title<input maxLength={120} value={contactTitle} onChange={(event) => setContactTitle(event.target.value)} placeholder="e.g. Account manager" /></label><label>Email<input type="email" maxLength={254} value={contactEmail} onChange={(event) => setContactEmail(event.target.value)} placeholder="name@example.com" /></label><label>Phone<input maxLength={50} value={contactPhone} onChange={(event) => setContactPhone(event.target.value)} placeholder="+256…" /></label></div>
              <label className="primary-contact-toggle"><input type="checkbox" checked={contactPrimary} onChange={(event) => setContactPrimary(event.target.checked)} /> Set as primary contact</label>
              <button className="button button-primary" type="submit" disabled={savingContact}>{savingContact ? "Saving…" : editingContactID ? "Save changes" : "Add contact"}</button>{editingContactID && <button className="contact-cancel" type="button" onClick={() => { setEditingContactID(""); setContactName(""); setContactTitle(""); setContactEmail(""); setContactPhone(""); setContactPrimary(false); }}>Cancel edit</button>}
            </form>}
          </section>
          <section className="detail-section">
            <div className="detail-section-heading"><div><h3>Compliance documents</h3><p>Metadata and verification status only; files remain private.</p></div><span>{documents.length}</span></div>
            {documents.length ? <div className="document-list">{documents.map((document) => <article className="document-row" key={document.id}><div className="document-main"><strong>{document.file_name}</strong><span>{document.document_type.replaceAll("_", " ")} · {(document.byte_size / 1024).toFixed(0)} KB · {document.content_type}</span>{document.verification_note && <small>Note: {document.verification_note}</small>}</div><div className="document-actions"><span className={"status-badge status-" + document.status}>{document.status}</span>{canVerifySuppliers && document.status === "pending" && <><button disabled={verifyingDocumentID === document.id} onClick={() => void verifySupplierDocument(document.id, "verified")}>Verify</button><button className="text-danger" disabled={verifyingDocumentID === document.id} onClick={() => void verifySupplierDocument(document.id, "rejected")}>Reject</button></>}</div></article>)}</div> : <p className="detail-empty">No compliance documents have been registered. Secure file upload will be enabled after private storage is configured.</p>}
          </section>
        </>}
      </section>
    </div>}
  </main>;
}
