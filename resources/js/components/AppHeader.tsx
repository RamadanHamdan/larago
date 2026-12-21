import { Link } from '@inertiajs/react';

export default function AppHeader({ back }: { back: { href: string; label: string } }) {
    return (
        <header className="flex items-center justify-between border-b border-gray-200 bg-white px-4 py-3 sm:px-6">
            <Link href="/dashboard" className="text-lg font-semibold text-gray-900">
                MabelHub
            </Link>
            <Link href={back.href} className="text-sm text-gray-600 hover:text-gray-900">
                {back.label}
            </Link>
        </header>
    );
}
