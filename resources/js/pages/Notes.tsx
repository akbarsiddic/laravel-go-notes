import { Form } from '@inertiajs/react';
import { useState } from 'react';

interface Note {
    id: number;
    notes: string;
    isDone: boolean;
    created_at: string;
}

interface Props {
    notes: Note[];
}

const docs = 'https://laravel.com/go/docs';

export default function Notes({ notes }: Props) {
    return (
        <div className="relative flex min-h-screen flex-col items-center justify-center overflow-hidden bg-white text-[#706f6c]">
            <div className="w-full max-w-2xl px-6">
                <header className="mb-6">
                    <h1 className="text-xl font-semibold text-zinc-800">Notes</h1>

                    <p className="mt-1 text-xs text-zinc-400">
                        {notes.length === 0 ? 'Nothing yet' : `${notes.length} note${notes.length === 1 ? '' : 's'}`}
                    </p>
                </header>

                <NotesCreate />

                <NotesList notes={notes} />
            </div>

            <footer className="absolute inset-x-0 bottom-6 flex items-center justify-center gap-4">
                <a
                    href={docs}
                    target="_blank"
                    className="font-medium text-zinc-450 underline decoration-zinc-500/30 underline-offset-4 transition hover:decoration-zinc-500 text-[11px]"
                >
                    Documentation
                </a>
            </footer>
        </div>
    );
}

function NotesCreate() {
    return (
        <Form action="/notes" method="post" resetOnSuccess disableWhileProcessing className="mb-8">
            {({ errors, processing }) => (
                <div className="flex items-start gap-3">
                    <div className="flex-1">
                        <input
                            type="text"
                            name="notes"
                            autoComplete="off"
                            placeholder="Write a note…"
                            className="w-full rounded-lg border border-zinc-200 px-4 py-2 text-sm text-zinc-800 outline-none transition focus:border-zinc-400"
                        />

                        {errors.notes && <p className="mt-1 text-xs text-red-600">{errors.notes}</p>}
                    </div>

                    <button
                        type="submit"
                        className="rounded-lg bg-zinc-800 px-4 py-2 text-sm font-medium text-white transition hover:bg-zinc-700 disabled:opacity-50"
                    >
                        {processing ? 'Saving…' : 'Add note'}
                    </button>
                </div>
            )}
        </Form>
    );
}

function NotesList({ notes }: Props) {
    if (notes.length === 0) {
        return <p className="text-sm">No notes found.</p>;
    }

    return (
        <ul className="space-y-4">
            {notes.map((note) => (
                <li key={note.id} className="rounded-lg border border-zinc-200 p-4">
                    <NoteItem note={note} />
                </li>
            ))}
        </ul>
    );
}

function NoteItem({ note }: { note: Note }) {
    const [editing, setEditing] = useState(false);

    if (editing) {
        return <NoteEdit note={note} onDone={() => setEditing(false)} />;
    }

    return (
        <div className="flex items-start gap-3">
            <NoteToggle note={note} />

            <div className="flex-1">
                <p className={note.isDone ? 'text-sm text-zinc-400 line-through' : 'text-sm text-zinc-800'}>
                    {note.notes}
                </p>

                <div className="mt-3 flex items-center justify-between gap-3">
                    <p className="text-xs text-zinc-400">{new Date(note.created_at).toLocaleDateString()}</p>

                    <div className="flex items-center gap-3">
                        <button
                            type="button"
                            onClick={() => setEditing(true)}
                            className="text-xs font-medium text-zinc-500 transition hover:text-zinc-700"
                        >
                            Edit
                        </button>

                        <Form action={`/notes/${note.id}`} method="delete">
                            {({ processing }) => (
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="text-xs font-medium text-red-600 transition hover:text-red-700 disabled:opacity-50"
                                >
                                    {processing ? 'Deleting…' : 'Delete'}
                                </button>
                            )}
                        </Form>
                    </div>
                </div>
            </div>
        </div>
    );
}

function NoteToggle({ note }: { note: Note }) {
    return (
        <Form
            action={`/toggle-notes/${note.id}`}
            method="patch"
            transform={() => ({ done: !note.isDone })}
            disableWhileProcessing
        >
            {({ processing }) => (
                <button
                    type="submit"
                    role="checkbox"
                    aria-checked={note.isDone}
                    aria-label={note.isDone ? 'Mark as not done' : 'Mark as done'}
                    className={`mt-0.5 flex size-5 shrink-0 items-center justify-center rounded-full border text-[10px] leading-none transition disabled:opacity-50 ${
                        note.isDone
                            ? 'border-zinc-800 bg-zinc-800 text-white'
                            : 'border-zinc-300 text-transparent hover:border-zinc-500'
                    }`}
                >
                    {processing ? '…' : '✓'}
                </button>
            )}
        </Form>
    );
}

function NoteEdit({ note, onDone }: { note: Note; onDone: () => void }) {
    return (
        <Form
            action={`/notes/${note.id}`}
            method="patch"
            onSuccess={onDone}
            disableWhileProcessing
            className="space-y-2"
        >
            {({ errors, processing }) => (
                <>
                    <input
                        type="text"
                        name="notes"
                        defaultValue={note.notes}
                        autoFocus
                        autoComplete="off"
                        className="w-full rounded-lg border border-zinc-200 px-4 py-2 text-sm text-zinc-800 outline-none transition focus:border-zinc-400"
                    />

                    {errors.notes && <p className="text-xs text-red-600">{errors.notes}</p>}

                    <div className="flex items-center gap-2">
                        <button
                            type="submit"
                            className="rounded-lg bg-zinc-800 px-3 py-1.5 text-xs font-medium text-white transition hover:bg-zinc-700 disabled:opacity-50"
                        >
                            {processing ? 'Saving…' : 'Save'}
                        </button>

                        <button
                            type="button"
                            onClick={onDone}
                            className="rounded-lg px-3 py-1.5 text-xs font-medium text-zinc-500 transition hover:text-zinc-700"
                        >
                            Cancel
                        </button>
                    </div>
                </>
            )}
        </Form>
    );
}
