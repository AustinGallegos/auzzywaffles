import { useState } from 'react';
import { loadStripe } from '@stripe/stripe-js';
import { Elements } from '@stripe/react-stripe-js';
import api from '../api';
import { useAuthState } from '../context/AuthContext';
import { STRIPE_PUBLISHABLE_KEY } from '../config';
import Logo from './Logo.jsx';
import HeaderAuthButtons from './HeaderAuthButtons.jsx';
import SupportFooter from './SupportFooter.jsx';

const stripePromise = loadStripe(STRIPE_PUBLISHABLE_KEY);

export default function BuyCreditsPage({ onBack }) {
  const creditPackage = { credits: 1000, price: 0.99 };

  const { loggedIn } = useAuthState();
  const [loading, setLoading] = useState(false);

  const handlePurchase = async (credits) => {
    if (!loggedIn) {
      alert('You must log in to purchase.');
      return;
    }
    setLoading(true);
    try {
      const stripe = await stripePromise;
      const res = await api.post('/create-checkout-session', { credits });
      const sessionId = res.data?.sessionId || res.data?.id;
      if (sessionId) {
        await stripe.redirectToCheckout({ sessionId });
      } else if (res.data?.url) {
        window.location.href = res.data.url;
      }
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  return (
    <Elements stripe={stripePromise}>
      <div className="appShell">
        <div className="appShell__backdrop" aria-hidden="true" />
        <div className="container creditsPage">
          <header className="appHeader creditsPage__header">
            <Logo />
            <div className="appHeader__actions">
              {onBack && (
                <button type="button" className="backButton" onClick={onBack}>
                  Home
                </button>
              )}
              <HeaderAuthButtons />
            </div>
          </header>

          <section className="creditsHero glassCard">
            <p className="creditsHero__eyebrow">Top up instantly</p>
            <h1 className="creditsHero__title">Boost your Stockpile</h1>
            <p className="creditsHero__copy">
              Can't wait for the next bonus? Jump back into the
              action with a refreshed stockpile.
            </p>
            {loading && (
              <p className="creditsHero__status" role="status">
                Preparing checkout…
              </p>
            )}
          </section>

          <div className="creditsGrid">
            <button
              type="button"
              className="creditPackage creditPackage--single glassCard"
              onClick={() => handlePurchase(creditPackage.credits)}
              disabled={loading}
            >
              <span className="creditPackage__eyebrow">Top up instantly</span>
              <span className="creditPackage__credits">
                {`🧇${creditPackage.credits.toLocaleString()}`}
              </span>
              <span className="creditPackage__price">${creditPackage.price}</span>
              <span className="creditPackage__cta">Purchase</span>
            </button>
          </div>

          <SupportFooter />
        </div>
      </div>
    </Elements>
  );
}
