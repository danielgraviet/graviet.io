import { getNetworkGraph, shortestPath } from "@/lib/network";
import { isToolsAuthenticated } from "@/lib/tools-auth";

export const runtime = "nodejs";

export async function GET(request: Request) {
  if (!isToolsAuthenticated(request, request.headers.get("x-tools-password"))) return Response.json({ error: "Invalid tools password." }, { status: 401 });
  const targetId = Number(new URL(request.url).searchParams.get("targetId"));
  if (!Number.isInteger(targetId)) return Response.json({ error: "A target person is required." }, { status: 400 });
  const graph = await getNetworkGraph();
  const path = shortestPath(graph, targetId);
  return Response.json({ path, distance: path ? path.length - 1 : null });
}
