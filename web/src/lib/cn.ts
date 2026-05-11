import { clsx, type ClassValue } from 'clsx';
import { twMerge } from 'tailwind-merge';

// `cn` joins class names with conflict-resolution (later tailwind classes
// win over earlier ones). Standard shadcn helper.
export function cn(...inputs: ClassValue[]): string {
  return twMerge(clsx(inputs));
}
