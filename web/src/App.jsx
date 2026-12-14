import { useEffect, useState } from "react";
import "./style.css";

const API_BASE = (import.meta.env.VITE_LINUXVERSE_API_URL || "").replace(/\/$/, "");
const providers = [
  { id: "incus", name: "Incus", category: "CONTAINERS + VMs", description: "Administra contenedores de sistema y máquinas virtuales desde una plataforma moderna de infraestructura local o remota.", symbol: "I", url: "https://linuxcontainers.org/incus/" },
  { id: "opennebula", name: "OpenNebula", category: "CLOUD + VIRTUALIZACIÓN", description: "Conecta infraestructura cloud y administra recursos virtualizados a través de un entorno unificado.", symbol: "O", url: "https://opennebula.io/" }
];

function Brand() {
  return <a href="/" className="lv-brand"><span className="lv-mark">L</span><span>LinuxVerse</span></a>;
}

function LandingPage() {
  return <main className="lv-site">
    <header className="lv-nav wrap">
      <Brand />
      <nav className="lv-nav-links"><a href="#platform">Plataforma</a><a href="#providers">Proveedores</a><a href="#how">Cómo funciona</a></nav>
      <div className="lv-nav-actions"><a href="/home" className="lv-text-link">Abrir Home ↗</a><a href="/home" className="lv-button lv-button-small">Explorar</a></div>
    </header>
    <section className="lv-hero wrap">
      <div className="lv-hero-copy">
        <div className="lv-eyebrow"><span className="lv-pulse" /> INFRAESTRUCTURA LINUX, CONECTADA</div>
        <h1>Tu mundo Linux.<br/><span>En un solo lugar.</span></h1>
        <p className="lv-lead">LinuxVerse conecta proveedores de infraestructura Linux en una experiencia clara. Administra tus entornos sin tener que aprender cada plataforma desde cero.</p>
        <div className="lv-hero-actions"><a href="/home" className="lv-button">Explorar LinuxVerse <span>↗</span></a><a href="#providers" className="lv-button lv-button-quiet">Conocer proveedores</a></div>
        <div className="lv-proof"><span className="lv-proof-dots"><i/><i/><i/></span><span>Una interfaz. Dos proveedores. Más claridad.</span></div>
      </div>
      <div className="lv-visual" aria-label="Vista conceptual de LinuxVerse Home">
        <div className="lv-orbit orbit-one"/><div className="lv-orbit orbit-two"/>
        <div className="lv-console"><div className="lv-console-top"><span><i/> linuxverse — overview</span><span>● ● ●</span></div>
          <div className="lv-console-body"><div className="lv-console-kicker">INFRASTRUCTURE OVERVIEW</div><div className="lv-console-title">Your Linux universe<span>_</span></div>
            <div className="lv-console-stats"><div><b>02</b><small>PROVIDERS</small></div><div><b>01</b><small>CORE</small></div><div><b>∞</b><small>POSSIBILITIES</small></div></div>
            <div className="lv-console-line"><span className="lv-mini-icon">I</span><div><b>Incus</b><small>Containers & virtual machines</small></div><em>OFFICIAL</em></div>
            <div className="lv-console-line"><span className="lv-mini-icon nebula">O</span><div><b>OpenNebula</b><small>Cloud & virtual infrastructure</small></div><em>OFFICIAL</em></div>
          </div>
        </div>
        <div className="lv-float-card"><span className="lv-float-icon">⌘</span><div><b>One control plane</b><small>Built around your infrastructure</small></div></div><div className="lv-visual-glow"/>
      </div>
    </section>
    <section className="lv-strip"><div className="wrap lv-strip-inner"><span>DESIGNED FOR REAL PEOPLE</span><span>OPEN INFRASTRUCTURE</span><span>ONE SIMPLE WORKSPACE</span><span>PROVIDER-AGNOSTIC CORE</span></div></section>
    <section className="lv-section wrap" id="platform"><div className="lv-section-heading"><div className="lv-eyebrow">01 / LA PLATAFORMA</div><h2>La potencia de Linux.<br/><span>Sin la complejidad innecesaria.</span></h2><p>LinuxVerse es una capa de coordinación, no otra distribución. Reúne información de tus proveedores y te ayuda a entender qué tienes, dónde está y cómo administrarlo.</p></div>
      <div className="lv-feature-grid"><article className="lv-feature"><span className="lv-feature-no">01</span><div className="lv-feature-icon">◫</div><h3>Una vista unificada</h3><p>Consulta tus entornos y proveedores desde un único espacio de trabajo.</p></article><article className="lv-feature"><span className="lv-feature-no">02</span><div className="lv-feature-icon">⌘</div><h3>Hecho para personas</h3><p>Una interfaz comprensible para quienes no viven dentro de una terminal.</p></article><article className="lv-feature"><span className="lv-feature-no">03</span><div className="lv-feature-icon">⟷</div><h3>Arquitectura extensible</h3><p>Un núcleo común para conectar proveedores con capacidades diferentes.</p></article></div>
    </section>
    <section className="lv-provider-section" id="providers"><div className="wrap"><div className="lv-section-heading"><div className="lv-eyebrow">02 / PROVEEDORES OFICIALES</div><h2>Dos motores.<br/><span>Un solo universo.</span></h2><p>LinuxVerse comienza con dos integraciones oficiales, cada una pensada para un tipo de infraestructura.</p></div>
      <div className="lv-provider-grid">{providers.map(p=><article className="lv-provider-card" key={p.id}><div className="lv-provider-head"><span className={p.id==="opennebula"?"lv-provider-symbol nebula":"lv-provider-symbol"}>{p.symbol}</span><span className="lv-provider-tag">{p.category}</span></div><h3>{p.name}</h3><p>{p.description}</p><div className="lv-card-foot"><span>Proveedor oficial</span><a href={p.url} target="_blank" rel="noreferrer">Sitio oficial ↗</a></div></article>)}</div>
      <p className="lv-provider-note">LinuxVerse no crea ni aloja infraestructura por sí mismo: conecta los sistemas que tú configuras.</p>
    </div></section>
    <section className="lv-section wrap lv-how" id="how"><div className="lv-section-heading"><div className="lv-eyebrow">03 / CÓMO FUNCIONA</div><h2>De tu proveedor<br/><span>a tu espacio de trabajo.</span></h2></div><div className="lv-steps"><div><b>01</b><h3>Conecta un nodo</h3><p>Instala el agente LinuxVerse en un host compatible y autoriza la conexión.</p></div><div><b>02</b><h3>Elige el proveedor</h3><p>Asocia el nodo con Incus u OpenNebula según la infraestructura disponible.</p></div><div><b>03</b><h3>Administra desde Home</h3><p>Consulta entornos y capacidades desde un panel unificado.</p></div></div></section>
    <section className="lv-cta wrap"><div><div className="lv-eyebrow">TU INFRAESTRUCTURA, TU ESPACIO</div><h2>Bienvenido a tu<br/>LinuxVerse.</h2></div><a href="/home" className="lv-button lv-button-light">Abrir LinuxVerse Home ↗</a></section>
    <footer className="lv-footer wrap"><Brand/><span>Una iniciativa de AtDev Dev</span><span>© 2026 LinuxVerse</span></footer>
  </main>;
}

function HomePage() {
  const [api, setApi] = useState({state:"checking", message:"Comprobando API..."});
  useEffect(() => {
    fetch(`${API_BASE}/api/status`, { headers: { Accept: "application/json" } })
      .then(r => { if (!r.ok) throw new Error(`HTTP ${r.status}`); return r.json(); })
      .then(data => setApi({state:"online", message:"API conectada", data}))
      .catch(() => setApi({state:"offline", message:"API no disponible"}));
  }, []);
  return <main className="lv-home-shell">
    <aside className="lv-sidebar"><Brand/><div className="lv-side-label">WORKSPACE</div><a className="lv-side-item active" href="#overview"><span>▦</span> Overview</a><a className="lv-side-item" href="#providers"><span>◈</span> Providers</a><a className="lv-side-item" href="#nodes"><span>⌘</span> Nodes</a><div className="lv-side-label lv-side-label-bottom">RESOURCES</div><a className="lv-side-item" href="https://github.com/Reaccionador2Jeje/LinuxVerse" target="_blank" rel="noreferrer"><span>⌁</span> GitHub ↗</a><div className="lv-sidebar-bottom"><div className="lv-user-avatar">G</div><div className="lv-user-copy"><b>Guest workspace</b><small>Public preview</small></div></div></aside>
    <section className="lv-home-main"><header className="lv-home-top"><div><span className="lv-breadcrumb">WORKSPACE /</span> Overview</div><div className="lv-home-top-actions"><span className={api.state==="online"?"lv-live-dot":"lv-api-offline"}>● {api.message.toUpperCase()}</span></div></header>
      <div className="lv-home-content" id="overview"><div className="lv-home-welcome"><div><div className="lv-eyebrow">LINUXVERSE CONTROL PLANE</div><h1>Workspace overview</h1><p>Your Linux infrastructure, organized in one place.</p></div><div className="lv-date-chip">CORE · INITIAL SETUP</div></div>
        <div className="lv-metric-grid"><div className="lv-metric"><span>CONNECTED NODES</span><b>0</b><small>No nodes connected yet</small></div><div className="lv-metric"><span>PROVIDERS</span><b>2</b><small>Official integrations</small></div><div className="lv-metric"><span>ENVIRONMENTS</span><b>0</b><small>Waiting for your first node</small></div><div className="lv-metric"><span>CORE STATUS</span><b className="lv-status-ready">READY</b><small>Workspace interface online</small></div></div>
        <div className="lv-home-section-title" id="providers"><div><span className="lv-eyebrow">PROVIDER CATALOG</span><h2>Your providers</h2></div><span className="lv-muted">2 official providers</span></div>
        <div className="lv-home-provider-list">{providers.map(p=><article className="lv-home-provider" key={p.id}><span className={p.id==="opennebula"?"lv-provider-symbol nebula":"lv-provider-symbol"}>{p.symbol}</span><div className="lv-home-provider-info"><b>{p.name}</b><p>{p.id==="incus"?"System containers and virtual machines":"Cloud and virtual infrastructure"}</p></div><span className="lv-connect-status">NOT CONNECTED</span><a className="lv-outline-button" href={p.url} target="_blank" rel="noreferrer">Provider ↗</a></article>)}</div>
        <div className="lv-home-bottom-grid"><article className="lv-empty-card" id="nodes"><div className="lv-empty-icon">⌘</div><span className="lv-eyebrow">NODES</span><h3>No nodes connected</h3><p>LinuxVerse will discover and display your infrastructure after a trusted node agent is paired.</p></article><article className="lv-empty-card" id="connect-info"><div className="lv-empty-icon">⟷</div><span className="lv-eyebrow">GETTING STARTED</span><h3>Connect your first provider</h3><p>Install the LinuxVerse Node Agent on a host that can access your Incus or OpenNebula service.</p><div className="lv-code-line">linuxverse provider list</div><small className="lv-code-note">Discovery adapters are currently read-only.</small></article></div>
        <div className="lv-home-disclaimer">Provider status is not live yet. This workspace shows the catalog and API status; it does not claim that remote infrastructure is connected.</div>
        <footer className="lv-home-footer"><a href="/">← Back to LinuxVerse website</a><span>LinuxVerse Core · AtDev Dev</span></footer>
      </div>
    </section>
  </main>;
}

export default function App() {
  return window.location.pathname.replace(/\/$/, "") === "/home" ? <HomePage/> : <LandingPage/>;
}
