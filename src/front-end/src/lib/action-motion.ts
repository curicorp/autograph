import { createContext } from 'svelte';
import type { ActionMotionConfig } from './app';

export const [getActionMotionContext, setActionMotionContext] =
	createContext<ActionMotionConfig>();
