import { Form, Head } from '@inertiajs/react';

const input =
    'mt-1.5 w-full rounded-lg border border-gray-300 px-3 py-2.5 text-sm text-gray-900 placeholder:text-gray-400 focus:border-blue-500 focus:ring-3 focus:ring-blue-500/20 focus:outline-none aria-invalid:border-red-500';

export default function Login() {
    return (
        <>
            <Head title="Masuk" />
            <main className="flex min-h-screen items-center justify-center bg-blue-50 px-4 py-10">
                <div className="w-full max-w-sm rounded-2xl bg-white p-8 shadow-xl">
                    <h1 className="text-2xl font-semibold text-gray-900">CRM</h1>
                    <p className="mt-1 text-sm text-gray-500">Masuk untuk melanjutkan.</p>

                    <Form action="/login" method="post" resetOnError={['password']} className="mt-6 space-y-4">
                        {({ errors, processing }) => (
                            <>
                                <label className="block text-sm font-medium text-gray-700">
                                    Email
                                    <input
                                        type="email"
                                        name="email"
                                        placeholder="nama@perusahaan.com"
                                        autoComplete="username"
                                        autoFocus
                                        required
                                        aria-invalid={Boolean(errors.email)}
                                        className={input}
                                    />
                                </label>
                                {errors.email && <p className="text-sm text-red-600">{errors.email}</p>}

                                <label className="block text-sm font-medium text-gray-700">
                                    Password
                                    <input
                                        type="password"
                                        name="password"
                                        placeholder="••••••••"
                                        autoComplete="current-password"
                                        required
                                        aria-invalid={Boolean(errors.password)}
                                        className={input}
                                    />
                                </label>
                                {errors.password && <p className="text-sm text-red-600">{errors.password}</p>}

                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="w-full cursor-pointer rounded-lg bg-blue-600 py-2.5 text-sm font-semibold text-white transition hover:bg-blue-700 focus-visible:ring-3 focus-visible:ring-blue-500/40 focus-visible:outline-none disabled:cursor-wait disabled:opacity-60"
                                >
                                    {processing ? 'Memproses…' : 'Masuk'}
                                </button>
                            </>
                        )}
                    </Form>
                </div>
            </main>
        </>
    );
}
