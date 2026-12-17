const providers = [
  { id: "incus", name: "Incus", category: "containers-and-vms", integration: "official", connection: "not-configured" },
  { id: "opennebula", name: "OpenNebula", category: "cloud-and-virtualization", integration: "official", connection: "not-configured" }
];

const headers = {
  "content-type": "application/json; charset=utf-8",
  "cache-control": "no-store",
  "access-control-allow-origin": "*",
  "access-control-allow-methods": "GET, POST, OPTIONS",
  "access-control-allow-headers": "content-type, authorization"
};
const json = (data, status = 200) => new Response(JSON.stringify(data), { status, headers });
const readJSON = async request => {
  try { return await request.json(); } catch { return null; }
};
const bearer = request => {
  const value = request.headers.get("authorization") || "";
  return value.startsWith("Bearer ") ? value.slice(7) : "";
};

export class NodeRegistry {
  constructor(ctx) { this.ctx = ctx; }

  async fetch(request) {
    const url = new URL(request.url);
    if (request.method === "GET" && url.pathname === "/stats") {
      const rows = await this.ctx.storage.list({ prefix: "node:" });
      let online = 0;
      const providerNodes = {};
      const now = Date.now();
      for (const node of rows.values()) {
        if (now - node.last_seen < 90000) {
          online++;
          for (const capability of (Array.isArray(node.providers) ? node.providers : [])) {
            if (capability && capability.available === true && typeof capability.id === "string") {
              providerNodes[capability.id] = (providerNodes[capability.id] || 0) + 1;
            }
          }
        }
      }
      return json({
        total: rows.size, online, offline: rows.size - online,
        provider_nodes: providerNodes,
        timestamp: new Date(now).toISOString()
      });
    }

    if (request.method === "POST" && url.pathname === "/enroll") {
      const body = await readJSON(request);
      if (!body || typeof body.hostname !== "string" || typeof body.os !== "string" || typeof body.architecture !== "string") {
        return json({ error: "invalid_node_payload" }, 400);
      }
      const id = crypto.randomUUID();
      const tokenBytes = crypto.getRandomValues(new Uint8Array(32));
      const token = Array.from(tokenBytes, b => b.toString(16).padStart(2, "0")).join("");
      const node = {
        id, hostname: body.hostname.slice(0, 128), os: body.os.slice(0, 160),
        architecture: body.architecture.slice(0, 64), agent_version: String(body.agent_version || "").slice(0, 32),
        token_hash: await digest(token), enrolled_at: new Date().toISOString(), last_seen: Date.now()
      };
      await this.ctx.storage.put("node:" + id, node);
      return json({ node_id: id, node_token: token, heartbeat_interval_seconds: 30 }, 201);
    }

    if (request.method === "POST" && url.pathname === "/heartbeat") {
      const body = await readJSON(request);
      if (!body || typeof body.node_id !== "string") return json({ error: "invalid_heartbeat" }, 400);
      const key = "node:" + body.node_id;
      const node = await this.ctx.storage.get(key);
      if (!node || !bearer(request) || await digest(bearer(request)) !== node.token_hash) {
        return json({ error: "unauthorized" }, 401);
      }
      node.last_seen = Date.now();
      if (typeof body.agent_version === "string") node.agent_version = body.agent_version.slice(0, 32);
      if (typeof body.hostname === "string") node.hostname = body.hostname.slice(0, 128);
      if (typeof body.os === "string") node.os = body.os.slice(0, 160);
      if (typeof body.architecture === "string") node.architecture = body.architecture.slice(0, 64);
      if (Array.isArray(body.providers)) {
        node.providers = body.providers
          .filter(item => item && typeof item.id === "string" && typeof item.available === "boolean")
          .slice(0, 16)
          .map(item => ({ id: item.id.slice(0, 48), available: item.available }));
      }
      await this.ctx.storage.put(key, node);
      return json({ node_id: node.id, status: "online", timestamp: new Date(node.last_seen).toISOString() });
    }

    return json({ error: "not_found" }, 404);
  }
}

async function digest(value) {
  const data = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(value));
  return Array.from(new Uint8Array(data), b => b.toString(16).padStart(2, "0")).join("");
}

export default {
  async fetch(request, env) {
    const url = new URL(request.url);
    if (request.method === "OPTIONS") return new Response(null, { status: 204, headers });
    if (url.pathname === "/api/health" || url.pathname === "/health") {
      if (request.method !== "GET") return json({ error: "method_not_allowed" }, 405);
      return json({ service: "LinuxVerse API", status: "operational", timestamp: new Date().toISOString() });
    }
    if (url.pathname === "/api/status" || url.pathname === "/status") {
      if (request.method !== "GET") return json({ error: "method_not_allowed" }, 405);
      const stats = await env.NODE_REGISTRY.getByName("global").fetch("https://registry/stats");
      const nodes = await stats.json();
      return json({
        service: "LinuxVerse", component: "home-api", status: "operational",
        mode: "node-registry", providers, nodes,
        capabilities: { liveNodeConnections: true, environmentDiscovery: false, lifecycleOperations: false },
        timestamp: new Date().toISOString()
      });
    }
    if (url.pathname === "/api/providers" || url.pathname === "/providers") {
      if (request.method !== "GET") return json({ error: "method_not_allowed" }, 405);
      return json({ providers, count: providers.length });
    }

    const registry = env.NODE_REGISTRY.getByName("global");
    if (url.pathname === "/api/nodes/enroll") {
      if (request.method !== "POST") return json({ error: "method_not_allowed" }, 405);
      if (!env.NODE_ENROLLMENT_TOKEN || bearer(request) !== env.NODE_ENROLLMENT_TOKEN) {
        return json({ error: "invalid_enrollment_token" }, 401);
      }
      const body = await readJSON(request);
      if (!body) return json({ error: "invalid_json" }, 400);
      return registry.fetch("https://registry/enroll", { method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify(body) });
    }
    if (url.pathname === "/api/nodes/heartbeat") {
      if (request.method !== "POST") return json({ error: "method_not_allowed" }, 405);
      const body = await readJSON(request);
      if (!body) return json({ error: "invalid_json" }, 400);
      return registry.fetch("https://registry/heartbeat", {
        method: "POST", headers: { "content-type": "application/json", "authorization": request.headers.get("authorization") || "" },
        body: JSON.stringify(body)
      });
    }
    if (url.pathname === "/api/nodes/stats") {
      if (request.method !== "GET") return json({ error: "method_not_allowed" }, 405);
      return registry.fetch("https://registry/stats");
    }
    return json({ error: "not_found", service: "linuxverse-api" }, 404);
  }
};
