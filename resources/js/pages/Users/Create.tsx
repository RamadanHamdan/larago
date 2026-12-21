import { Form, Head, Link } from '@inertiajs/react';
import { useState } from 'react';

const input =
    'mt-1.5 w-full rounded-lg border border-gray-300 bg-white px-3 py-2.5 text-sm text-gray-900 placeholder:text-gray-400 focus:border-blue-500 focus:ring-3 focus:ring-blue-500/20 focus:outline-none aria-invalid:border-red-500';

function Field({ label, error, children }: { label: string; error?: string; children: React.ReactNode }) {
    return (
        <div>
            <label className="block text-sm font-medium text-gray-700">
                {label}
                {children}
            </label>
            {error && <p className="mt-1 text-sm text-red-600">{error}</p>}
        </div>
    );
}

export default function Create({ roles }: { roles: string[] }) {
    const [role, setRole] = useState(roles.includes('SALES') ? 'SALES' : (roles[0] ?? ''));

    return (
        <>
            <Head title="Tambah akun" />
            <div className="min-h-screen bg-gray-50">
                <header className="flex items-center justify-between border-b border-gray-200 bg-white px-4 py-3 sm:px-6">
                    <Link href="/dashboard" className="text-lg font-semibold text-gray-900">
                        MabelHub
                    </Link>
                    <Link href="/users" className="text-sm text-gray-600 hover:text-gray-900">
                        ← Daftar akun
                    </Link>
                </header>

                <main className="mx-auto max-w-lg p-4 sm:p-6">
                    <h1 className="text-xl font-semibold text-gray-900">Tambah akun</h1>
                    <p className="mt-1 text-sm text-gray-500">Buat akun baru, misalnya untuk sales.</p>

                    <Form
                        action="/users"
                        method="post"
                        resetOnError={['password', 'password_confirmation']}
                        className="mt-6 space-y-4 rounded-2xl border border-gray-200 bg-white p-6"
                    >
                        {({ errors, processing }) => (
                            <>
                                <Field label="Nama lengkap" error={errors.full_name}>
                                    <input
                                        name="full_name"
                                        required
                                        autoFocus
                                        aria-invalid={Boolean(errors.full_name)}
                                        className={input}
                                    />
                                </Field>
                                <Field label="Email" error={errors.email}>
                                    <input
                                        type="email"
                                        name="email"
                                        required
                                        aria-invalid={Boolean(errors.email)}
                                        className={input}
                                    />
                                </Field>
                                <Field label="Username" error={errors.username}>
                                    <input
                                        name="username"
                                        required
                                        autoCapitalize="none"
                                        aria-invalid={Boolean(errors.username)}
                                        className={input}
                                    />
                                </Field>
                                <Field label="Role" error={errors.role}>
                                    <select
                                        name="role"
                                        value={role}
                                        onChange={(event) => setRole(event.target.value)}
                                        aria-invalid={Boolean(errors.role)}
                                        className={input}
                                    >
                                        {roles.map((value) => (
                                            <option key={value} value={value}>
                                                {value.replaceAll('_', ' ')}
                                            </option>
                                        ))}
                                    </select>
                                </Field>
                                {role === 'SALES' && (
                                    <Field label="Kode sales (opsional)" error={errors.sales_code}>
                                        <input
                                            name="sales_code"
                                            aria-invalid={Boolean(errors.sales_code)}
                                            className={input}
                                        />
                                    </Field>
                                )}
                                <Field label="Password" error={errors.password}>
                                    <input
                                        type="password"
                                        name="password"
                                        required
                                        autoComplete="new-password"
                                        aria-invalid={Boolean(errors.password)}
                                        className={input}
                                    />
                                </Field>
                                <Field label="Ulangi password" error={errors.password_confirmation}>
                                    <input
                                        type="password"
                                        name="password_confirmation"
                                        required
                                        autoComplete="new-password"
                                        className={input}
                                    />
                                </Field>

                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="w-full cursor-pointer rounded-lg bg-blue-600 py-2.5 text-sm font-semibold text-white transition hover:bg-blue-700 focus-visible:ring-3 focus-visible:ring-blue-500/40 focus-visible:outline-none disabled:cursor-wait disabled:opacity-60"
                                >
                                    {processing ? 'Menyimpan…' : 'Simpan akun'}
                                </button>
                            </>
                        )}
                    </Form>
                </main>
            </div>
        </>
    );
}
