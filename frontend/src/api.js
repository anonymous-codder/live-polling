const BASE = import.meta.env.VITE_API_URL || "http://localhost:8080";

export class ApiError extends Error {
  constructor(message, status) {
    super(message);
    this.status = status;
  }
}

// Every voter gets a random ID, kept in this browser. The server uses it to stop double votes.
export function getVoterId() {
  let id = localStorage.getItem("voterId");
  if (!id) {
    id = "v-" + crypto.randomUUID();
    localStorage.setItem("voterId", id);
  }
  return id;
}

function getToken() {
  return localStorage.getItem("token");
}

// One helper for every call to the Go server.
//   auth: true  -> send the login token
//   voter: true -> send the voter ID
export async function api(path, { method = "GET", body, auth = false, voter = false } = {}) {
  const headers = {};
  if (body !== undefined) headers["Content-Type"] = "application/json";
  if (auth && getToken()) headers.Authorization = `Bearer ${getToken()}`;
  if (voter) headers["X-Voter-ID"] = getVoterId();

  let res;
  try {
    res = await fetch(`${BASE}/api${path}`, {
      method,
      headers,
      body: body !== undefined ? JSON.stringify(body) : undefined,
    });
  } catch {
    throw new ApiError("Cannot reach the server. Please check your connection.", 0);
  }

  const data = res.status === 204 ? null : await res.json().catch(() => null);

  if (!res.ok) {
    // An expired or invalid token: tell the app to log the user out.
    if (res.status === 401 && auth) window.dispatchEvent(new Event("auth-expired"));
    throw new ApiError(data?.error || "Something went wrong", res.status);
  }
  return data;
}

export const API_BASE = BASE;