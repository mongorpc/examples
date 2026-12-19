#!/usr/bin/env node
// Mints an HS256 JWT for the examples, signed with the same secret as
// infra/docker-compose.yml. Development only: in production your identity
// provider issues the tokens.
//
//   node infra/token.mjs alice            # token for user "alice", valid 1h
//   node infra/token.mjs ops --admin      # admin token (bypasses rules)
//   node infra/token.mjs alice --ttl 600  # valid 10 minutes
import { createHmac } from 'node:crypto';

const args = process.argv.slice(2);
const sub = args.find((a, i) => !a.startsWith('--') && args[i - 1] !== '--ttl') ?? 'alice';
const ttlIdx = args.indexOf('--ttl');
const ttl = ttlIdx >= 0 ? Number(args[ttlIdx + 1]) : 3600;
const secret = process.env.MONGORPC_JWT_SECRET ?? 'dev-jwt-secret-change-me';

const now = Math.floor(Date.now() / 1000);
const payload = { sub, email: `${sub}@example.com`, iat: now, exp: now + ttl };
if (args.includes('--admin')) payload.admin = true;

const b64 = (v) => Buffer.from(JSON.stringify(v)).toString('base64url');
const unsigned = `${b64({ alg: 'HS256', typ: 'JWT' })}.${b64(payload)}`;
const sig = createHmac('sha256', secret).update(unsigned).digest('base64url');
console.log(`${unsigned}.${sig}`);
