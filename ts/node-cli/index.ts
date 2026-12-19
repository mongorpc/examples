// Todo CLI on MongoRPC, using @mongorpc/client over the Connect protocol.
//
//   export MONGORPC_TOKEN=$(node ../../infra/token.mjs alice)
//   npm start                     # interactive
//   npm start -- add "Buy milk"   # or one command at a time
//   npm start -- list
import { randomUUID } from 'node:crypto';
import * as readline from 'node:readline/promises';
import { MongoRPCClient } from '@mongorpc/client';

type Todo = {
    _id?: string;
    title: string;
    done: boolean;
    owner: string;
    createdAt: Date;
};

const token = process.env.MONGORPC_TOKEN;
const user = token ? JSON.parse(Buffer.from(token.split('.')[1] ?? '', 'base64url').toString()).sub : undefined;
if (!token || !user) {
    console.error('Set MONGORPC_TOKEN to a JWT, for example: export MONGORPC_TOKEN=$(node ../../infra/token.mjs alice)');
    process.exit(1);
}

const client = new MongoRPCClient({ address: process.env.MONGORPC_ADDRESS ?? 'localhost:50051', token });
const todos = client.db('examples').collection<Todo>('todos');

async function run(cmd: string, arg: string): Promise<void> {
    switch (cmd) {
        case 'list': {
            // The read rule returns only this user's todos; filtering on owner
            // as well lets MongoDB use the index.
            const list = await todos.find({ filter: { owner: user }, sort: { createdAt: 1 } });
            if (list.length === 0) console.log('No todos yet.');
            for (const t of list) console.log(`[${t.done ? 'x' : ' '}] ${t.title}  (${t._id})`);
            return;
        }
        case 'add': {
            if (!arg) throw new Error('usage: add <text>');
            // owner must equal your user id: the create rule checks it.
            const res = await todos.insertOne({ title: arg, done: false, owner: user, createdAt: new Date() });
            console.log('Added', res.insertedId);
            return;
        }
        case 'done':
            // With an idempotency key the server applies this at most once,
            // however many times it is retried.
            await todos.updateById(arg, { $set: { done: true } }, { idempotencyKey: randomUUID() });
            console.log('Done.');
            return;
        case 'delete':
            await todos.deleteById(arg);
            console.log('Deleted.');
            return;
        default:
            throw new Error(`unknown command "${cmd}" (list, add, done, delete, exit)`);
    }
}

const [cmd, ...rest] = process.argv.slice(2);
if (cmd) {
    try {
        await run(cmd, rest.join(' '));
    } catch (err) {
        console.error(String(err));
        process.exitCode = 1;
    }
    await client.close();
} else {
    console.log(`Todo CLI, signed in as ${user}\nCommands: list, add <text>, done <id>, delete <id>, exit`);
    const rl = readline.createInterface({ input: process.stdin, output: process.stdout });
    for (;;) {
        const line = (await rl.question('> ')).trim();
        const [c = '', ...a] = line.split(' ');
        if (c === 'exit') break;
        try {
            await run(c, a.join(' '));
        } catch (err) {
            console.error('Error:', String(err));
        }
    }
    rl.close();
    await client.close();
}
