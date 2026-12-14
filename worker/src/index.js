const providers = [
  { id: "incus", name: "Incus", category: "containers-and-vms", integration: "official", connection: "not-configured" },
  { id: "opennebula", name: "OpenNebula", category: "cloud-and-virtualization", integration: "official", connection: "not-configured" }
];

const json = (data, status = 200) => new Response(JSON.stringify(data, null, 2), {
  status,
  headers: {
    "content-type": "application/json; charset=utf-8",
    "cache-control": "no-store",
    "access-control-allow-origin": "*",
    "access-control-allow-methods": "GET, OPTIONS",
    "access-control-allow-headers": "content-type, authorization"
  }
});

export default {
  async fetch(request) {
    const url = new URL(request.url);
    if (request.method === "OPTIONS") return new Response(null, { status: 204, headers: {
      "access-control-allow-origin": "*",
      "access-control-allow-methods": "GET, OPTIONS",
      "access-control-allow-headers": "content-type, authorization",
      "access-control-max-age": "86400"
    }});
    if (request.method !== "GET") return json({ error: "method_not_allowed" }, 405);

    if (url.pathname === "/api/health" || url.pathname === "/health") {
      return json({ service: "LinuxVerse API", status: "operational", timestamp: new Date().toISOString() });
    }
    if (url.pathname === "/api/status" || url.pathname === "/status") {
      return json({
        service: "LinuxVerse",
        component: "home-api",
        status: "operational",
        mode: "catalog-preview",
        providers,
        capabilities: { liveNodeConnections: false, environmentDiscovery: false, lifecycleOperations: false },
        timestamp: new Date().toISOString()
      });
    }
    if (url.pathname === "/api/providers" || url.pathname === "/providers") {
      return json({ providers, count: providers.length });
    }
    return json({ error: "not_found", service: "linuxverse-api" }, 404);
  }
};