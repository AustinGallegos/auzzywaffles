const API_BASE_URL = import.meta.env.VITE_API_BASE_URL;
const STRIPE_PUBLISHABLE_KEY = import.meta.env.VITE_STRIPE_PUBLISHABLE_KEY;

if (!API_BASE_URL) {
  throw new Error('VITE_API_BASE_URL is not defined');
}

if (!STRIPE_PUBLISHABLE_KEY) {
  throw new Error('VITE_STRIPE_PUBLISHABLE_KEY is not defined');
}

export { API_BASE_URL, STRIPE_PUBLISHABLE_KEY };
