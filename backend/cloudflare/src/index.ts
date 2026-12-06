// Hiscore API for Liquidator, served by a Cloudflare Worker backed by D1.
// Same API as the Go backend in ../backend.go:
//   GET  /  -> [{"name": string, "score": number}, ...] (top 10, best first)
//   POST /  <- {"name": string, "score": number}

export interface Env {
	DB: D1Database;
}

const MAX_HISCORES = 10;
const MAX_NAME_LENGTH = 16; // Matches maxNameLength in the game
const MAX_SCORE = 10_000_000;

interface HiScore {
	name: string;
	score: number;
}

// Returns a cleaned-up score, or null if the request body isn't a valid one.
function parseHiScore(body: unknown): HiScore | null {
	if (typeof body !== "object" || body === null) {
		return null;
	}
	const { name, score } = body as Record<string, unknown>;
	if (typeof name !== "string" || typeof score !== "number") {
		return null;
	}
	// The game's font only has printable ASCII
	const cleanName = name.replace(/[^\x20-\x7e]/g, "").trim().slice(0, MAX_NAME_LENGTH);
	if (cleanName === "" || !Number.isInteger(score) || score <= 0 || score > MAX_SCORE) {
		return null;
	}
	return { name: cleanName, score };
}

export default {
	async fetch(request: Request, env: Env): Promise<Response> {
		if (new URL(request.url).pathname !== "/") {
			return new Response("Not found", { status: 404 });
		}

		switch (request.method) {
			case "GET": {
				const { results } = await env.DB.prepare(
					"SELECT name, score FROM scores ORDER BY score DESC, id ASC LIMIT ?",
				)
					.bind(MAX_HISCORES)
					.all<HiScore>();
				return Response.json(results);
			}
			case "POST": {
				const body = await request.json().catch(() => null);
				const entry = parseHiScore(body);
				if (entry === null) {
					return new Response("Invalid hiscore", { status: 400 });
				}
				await env.DB.prepare("INSERT INTO scores (name, score) VALUES (?, ?)")
					.bind(entry.name, entry.score)
					.run();
				return Response.json(entry, { status: 201 });
			}
			default:
				return new Response("Method not allowed", {
					status: 405,
					headers: { Allow: "GET, POST" },
				});
		}
	},
} satisfies ExportedHandler<Env>;
