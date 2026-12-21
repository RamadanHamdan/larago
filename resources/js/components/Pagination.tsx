import { Link } from '@inertiajs/react';
import type { PaginationLink } from '@/types/pagination';

export default function Pagination({ links }: { links: PaginationLink[] }) {
    if (links.length <= 3) return null;

    return (
        <nav className="flex flex-wrap gap-1" aria-label="Halaman">
            {links.map((link, index) => {
                const className = `rounded-md px-3 py-1.5 text-sm ${
                    link.active ? 'bg-blue-600 font-semibold text-white' : 'text-gray-700 hover:bg-gray-100'
                }`;

                return link.url ? (
                    <Link
                        key={index}
                        href={link.url}
                        className={className}
                        dangerouslySetInnerHTML={{ __html: link.label }}
                    />
                ) : (
                    <span key={index} className="px-3 py-1.5 text-sm text-gray-400">
                        {link.label}
                    </span>
                );
            })}
        </nav>
    );
}
