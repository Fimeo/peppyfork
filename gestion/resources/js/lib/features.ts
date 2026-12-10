import { usePage } from '@inertiajs/react';
import type { Feature, SharedProps } from './types';

// useFeatures tells which optional features the box has on, to hide what it has not...
export function useFeatures(): (feature: Feature) => boolean {
    const { features } = usePage<SharedProps>().props;
    return (feature) => features?.[feature] === true;
}
