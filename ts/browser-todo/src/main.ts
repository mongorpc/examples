// Offline-first todos in the browser with @mongorpc/client.
//
// - The client speaks the Connect protocol over fetch, so it talks to the
//   MongoRPC server directly (the server allows this origin with
//   --cors-origins http://localhost:5173).
// - `offline` keeps a cache in IndexedDB: the list renders from the cache at
//   once, writes made offline show up immediately and are sent, in order and
//   with idempotency keys, when the connection returns.
// - `onQuerySnapshot` keeps the list live through a resumable change stream,
//   so changes from other tabs, devices and the CLIs appear here too.
import { MongoRPCClient, indexedDBStore } from '@mongorpc/client';

type Todo = { _id?: string; title: string; done: boolean; owner: string; createdAt: Date };

const $ = <T extends HTMLElement>(id: string) => document.getElementById(id) as T;
const status = $('status');

// A real app gets this token from its identity provider (Auth0, Clerk,
// Firebase Auth, Supabase Auth, your own backend...). For the example you
// paste one minted with infra/token.mjs.
const token = localStorage.getItem('mongorpc-token');
if (!token) {
    status.textContent = 'Not signed in.';
    $('signin').style.display = 'flex';
    $('signin').addEventListener('submit', (e) => {
        e.preventDefault();
        localStorage.setItem('mongorpc-token', $<HTMLInputElement>('token').value.trim());
        location.reload();
    });
} else {
    start(token);
}

async function start(token: string): Promise<void> {
    const user: string = JSON.parse(atob(token.split('.')[1].replace(/-/g, '+').replace(/_/g, '/'))).sub;

    const client = new MongoRPCClient({
        baseUrl: import.meta.env.VITE_MONGORPC_URL ?? 'http://localhost:50051',
        token,
        offline: {
            store: indexedDBStore('mongorpc-browser-todo'),
            onSyncError: ({ write, error }) => console.warn('The server rejected a queued write', write, error),
        },
    });
    const todos = client.db('examples').collection<Todo>('todos');

    $('app').hidden = false;
    $('signout').addEventListener('click', async () => {
        await client.clearPersistence(); // drop this user's cache and queue
        localStorage.removeItem('mongorpc-token');
        location.reload();
    });

    $('add').addEventListener('submit', async (e) => {
        e.preventDefault();
        const input = $<HTMLInputElement>('title');
        // Queued and applied locally at once; works offline.
        await todos.insertOne({ title: input.value, done: false, owner: user, createdAt: new Date() });
        input.value = '';
    });

    const list = $<HTMLUListElement>('list');
    list.addEventListener('change', async (e) => {
        const box = e.target as HTMLInputElement;
        await todos.updateById(box.dataset.id!, { $set: { done: box.checked } });
    });
    list.addEventListener('click', async (e) => {
        const btn = (e.target as HTMLElement).closest('button');
        if (btn?.dataset.id) await todos.deleteById(btn.dataset.id);
    });

    // Cached result first, then the server's, then every change.
    for await (const snap of todos.onQuerySnapshot({ owner: user })) {
        const docs = [...snap.documents].sort((a, b) => +new Date(a.createdAt) - +new Date(b.createdAt));
        list.replaceChildren(...docs.map(render));
        const pending = await client.pendingWriteCount();
        status.textContent = `Signed in as ${user} · ${snap.metadata?.fromCache ? 'offline, showing cached data' : 'live'}` +
            (pending ? ` · ${pending} change(s) waiting to sync` : '');
    }
}

function render(t: Todo): HTMLLIElement {
    const li = document.createElement('li');
    li.className = t.done ? 'done' : '';
    const box = document.createElement('input');
    box.type = 'checkbox';
    box.checked = t.done;
    box.dataset.id = t._id;
    const title = document.createElement('span');
    title.textContent = t.title; // textContent, never innerHTML, for user data
    const del = document.createElement('button');
    del.textContent = 'Delete';
    del.dataset.id = t._id;
    li.append(box, title, del);
    return li;
}
