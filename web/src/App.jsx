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

export function HomePage() {
  const [api, setApi] = useState({ state: "checking", message: "Comprobando API..." });
  const [refreshing, setRefreshing] = useState(false);

  async function loadStatus(isRefresh = false) {
    if (!API_BASE) {
      setApi({ state: "offline", message: "API sin configurar", error: "Falta VITE_LINUXVERSE_API_URL en la compilación de Pages." });
      return;
    }
    if (isRefresh) setRefreshing(true);
    try {
      const response = await fetch(`${API_BASE}/api/status`, {
        headers: { Accept: "application/json" },
        cache: "no-store"
      });
      if (!response.ok) throw new Error(`La API respondió HTTP ${response.status}`);
      const data = await response.json();
      if (!Array.isArray(data.providers)) throw new Error("La respuesta de la API no incluye un catálogo válido.");
      setApi({ state: "online", message: "API conectada", data, checkedAt: new Date() });
    } catch (error) {
      setApi({ state: "offline", message: "API no disponible", error: error.message });
    } finally {
      setRefreshing(false);
    }
  }

  useEffect(() => {
    loadStatus();
    const interval = window.setInterval(() => loadStatus(), 60000);
    return () => window.clearInterval(interval);
  }, []);

  const catalog = api.data?.providers || providers;
  const capabilities = api.data?.capabilities || {};
  const connectedCount = catalog.filter(p => p.connection === "connected").length;
  const discoveryEnabled = capabilities.environmentDiscovery === true;
  const lifecycleEnabled = capabilities.lifecycleOperations === true;
  const nodeStats = api.data?.nodes || { total: 0, online: 0, offline: 0 };

  return <main className="lv-home-shell">
    <aside className="lv-sidebar">
      <Brand/>
      <div className="lv-side-label">WORKSPACE</div>
      <a className="lv-side-item active" href="#overview"><span>▦</span> Overview</a>
      <a className="lv-side-item" href="#providers"><span>◈</span> Providers</a>
      <a className="lv-side-item" href="#nodes"><span>⌘</span> Nodes</a>
      <div className="lv-side-label lv-side-label-bottom">RESOURCES</div>
      <a className="lv-side-item" href="https://github.com/Reaccionador2Jeje/LinuxVerse" target="_blank" rel="noreferrer"><span>⌁</span> GitHub ↗</a>
      <a className="lv-side-item" href="https://linuxverse-api.cristopheriguaran-7.workers.dev/api/health" target="_blank" rel="noreferrer"><span>◉</span> API health ↗</a>
      <div className="lv-sidebar-bottom"><div className="lv-user-avatar">G</div><div className="lv-user-copy"><b>Guest workspace</b><small>Public preview · sin cuenta</small></div></div>
    </aside>
    <section className="lv-home-main">
      <header className="lv-home-top">
        <div><span className="lv-breadcrumb">WORKSPACE /</span> Overview</div>
        <div className="lv-home-top-actions">
          <span className={api.state === "online" ? "lv-live-dot" : "lv-api-offline"}>● {api.message.toUpperCase()}</span>
          <button className="lv-refresh-button" onClick={() => loadStatus(true)} disabled={refreshing}>{refreshing ? "Actualizando…" : "↻ Actualizar"}</button>
        </div>
      </header>
      <div className="lv-home-content" id="overview">
        <div className="lv-home-welcome">
          <div><div className="lv-eyebrow">LINUXVERSE CONTROL PLANE</div><h1>Tu infraestructura, en contexto.</h1><p>Un espacio para consultar proveedores y, más adelante, administrar nodos Linux.</p></div>
          <div className="lv-date-chip">CORE · {api.state === "online" ? "API DISPONIBLE" : "MODO PREVIEW"}</div>
        </div>

        {api.state === "offline" && <div className="lv-api-warning"><b>No pudimos consultar LinuxVerse API.</b><span>{api.error || "Comprueba la conexión e inténtalo de nuevo."}</span></div>}

        <div className="lv-metric-grid">
          <div className="lv-metric"><span>NODOS CONECTADOS</span><b>{nodeStats.online}</b><small>{nodeStats.total} registrados · {nodeStats.offline} desconectados</small></div>
          <div className="lv-metric"><span>PROVEEDORES</span><b>{catalog.length}</b><small>Integraciones en el catálogo</small></div>
          <div className="lv-metric"><span>PROVEEDORES CONECTADOS</span><b>{connectedCount}</b><small>Conexiones confirmadas por la API</small></div>
          <div className="lv-metric"><span>DESCUBRIMIENTO</span><b className={discoveryEnabled ? "lv-status-ready" : "lv-status-pending"}>{discoveryEnabled ? "ACTIVO" : "PENDIENTE"}</b><small>Detección de entornos remotos</small></div>
        </div>

        <div className="lv-home-section-title" id="providers"><div><span className="lv-eyebrow">PROVIDER CATALOG</span><h2>Proveedores disponibles</h2></div><span className="lv-muted">{catalog.length} integraciones</span></div>
        <div className="lv-home-provider-list">
          {catalog.map(p => <article className="lv-home-provider" key={p.id}>
            <span className={p.id === "opennebula" ? "lv-provider-symbol nebula" : "lv-provider-symbol"}>{p.id === "incus" ? "I" : p.id === "opennebula" ? "O" : p.name?.slice(0,1) || "?"}</span>
            <div className="lv-home-provider-info"><b>{p.name}</b><p>{p.category === "containers-and-vms" ? "Contenedores de sistema y máquinas virtuales" : p.category === "cloud-and-virtualization" ? "Cloud y virtualización" : p.category}</p></div>
            <span className={p.connection === "connected" ? "lv-connect-status lv-connect-ok" : "lv-connect-status"}>{p.connection === "connected" ? "CONECTADO" : "NO CONFIGURADO"}</span>
            <a className="lv-outline-button" href={p.id === "incus" ? "https://linuxcontainers.org/incus/" : "https://opennebula.io/"} target="_blank" rel="noreferrer">Detalles ↗</a>
          </article>)}
        </div>

        <div className="lv-home-section-title" id="nodes"><div><span className="lv-eyebrow">VERSE NODES</span><h2>Nodos e infraestructura</h2></div><span className="lv-muted">{nodeStats.total} registrados</span></div>
        <div className="lv-home-bottom-grid">
          <article className="lv-empty-card"><div className="lv-empty-icon">⌘</div><span className="lv-eyebrow">NODE MANAGEMENT</span><h3>Verse Node Registry</h3><p>El registro recibe emparejamientos autenticados y heartbeats. Los nodos se marcan desconectados si dejan de enviar señales durante 90 segundos.</p><span className="lv-feature-state">{nodeStats.online} ONLINE · {nodeStats.offline} OFFLINE</span></article>
          <article className="lv-empty-card"><div className="lv-empty-icon">⟷</div><span className="lv-eyebrow">CAPABILITIES</span><h3>Estado real de las funciones</h3><ul className="lv-capability-list"><li><span>Catálogo de proveedores</span><b className="lv-cap-on">ACTIVO</b></li><li><span>Registro de nodos</span><b className="lv-cap-on">ACTIVO</b></li><li><span>Descubrimiento</span><b>{discoveryEnabled ? "ACTIVO" : "PENDIENTE"}</b></li><li><span>Acciones de máquinas</span><b>{lifecycleEnabled ? "ACTIVO" : "PENDIENTE"}</b></li></ul></article>
        </div>

        <div className="lv-home-disclaimer">LinuxVerse Home muestra el registro y la disponibilidad de Verse Nodes. La ejecución remota, el descubrimiento de entornos y las acciones sobre máquinas siguen deshabilitados.</div>
        <div className="lv-api-meta"><span>API: {API_BASE || "no configurada"}</span><span>{api.checkedAt ? `Última comprobación: ${api.checkedAt.toLocaleTimeString()}` : "Esperando primera comprobación"}</span></div>
        <footer className="lv-home-footer"><a href="/">← Volver al sitio de LinuxVerse</a><span>LinuxVerse Core · AtDev Dev</span></footer>
      </div>
    </section>
  </main>;
}

function isHomeRoute(pathname) {
  const normalized = pathname.replace(/\/+$/, "") || "/";
  return normalized === "/home" || normalized.startsWith("/home/");
}

export default function App() {
  return isHomeRoute(window.location.pathname) ? <HomePage/> : <LandingPage/>;
}
