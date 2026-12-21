export interface PaginationLink {
    url: string | null;
    label: string;
    active: boolean;
}

export interface Paginated<T> {
    data: T[];
    from: number | null;
    to: number | null;
    total: number;
    links: PaginationLink[];
}
