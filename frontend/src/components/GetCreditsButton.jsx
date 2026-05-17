import { useEffect, useState } from 'react';
import { useLocation, useNavigate } from 'react-router-dom';
import { useAuthState, useAuthDispatch } from '../context/AuthContext';
import api from '../api';

export default function GetCreditsButton() {
  const { loggedIn } = useAuthState();
  const dispatch = useAuthDispatch();
  const [loading, setLoading] = useState(false);
  const [canClaim, setCanClaim] = useState(false);
  const [next, setNext] = useState(null);
  const [nextAmount, setNextAmount] = useState(250);
  const [isLive, setIsLive] = useState(false);
  const [nowMs, setNowMs] = useState(() => Date.now());
  const navigate = useNavigate();
  const location = useLocation();

  const fetchStatus = async () => {
    try {
      const res = await api.get('/reward');
      setCanClaim(res.data.canClaim === true);
      setNext(res.data.next ? new Date(res.data.next) : null);
      setNextAmount(typeof res.data.nextAmount === 'number' ? res.data.nextAmount : 250);
      setIsLive(res.data.isLive === true);
    } catch (err) {
      console.error(err);
      setIsLive(false);
      setCanClaim(false);
      setNext(null);
    }
  };

  useEffect(() => {
    if (loggedIn) fetchStatus();
  }, [loggedIn]);

  useEffect(() => {
    const id = setInterval(() => setNowMs(Date.now()), 1000);
    return () => clearInterval(id);
  }, []);

  useEffect(() => {
    if (!next) return;
    const timeout = next.getTime() - Date.now();
    if (timeout <= 0) {
      fetchStatus();
      return;
    }
    const id = setTimeout(fetchStatus, timeout);
    return () => clearTimeout(id);
  }, [next]);

  if (!loggedIn) return null;

  const handleClick = () => {
    if (!isLive || loading || !canClaim) {
      return;
    }
    setLoading(true);
    (async () => {
      try {
        await new Promise((resolve) => setTimeout(resolve, 3000));
        const res = await api.post('/reward');
        dispatch({ type: 'UPDATE_BALANCE', balance: res.data.balance });
        setCanClaim(res.data.canClaim === true);
        setNext(res.data.next ? new Date(res.data.next) : null);
        setNextAmount(typeof res.data.nextAmount === 'number' ? res.data.nextAmount : 250);
        setIsLive(res.data.isLive === true);
      } catch (err) {
        console.error(err);
        await fetchStatus();
      } finally {
        setLoading(false);
      }
    })();
  };

  const countdownLabel = (() => {
    if (!next) return null;
    const remainingMs = Math.max(next.getTime() - nowMs, 0);
    const totalSeconds = Math.ceil(remainingMs / 1000);
    const minutes = Math.floor(totalSeconds / 60);
    const seconds = totalSeconds % 60;
    return `Next reward in ${String(minutes).padStart(2, '0')}:${String(seconds).padStart(2, '0')}`;
  })();

  let label;
  if (loading) {
    label = 'Depositing credits…';
  } else if (!isLive) {
    label = 'Available only while stream is live';
  } else if (canClaim) {
    label = `Get Free Credits (${nextAmount.toLocaleString()})`;
  } else if (countdownLabel) {
    label = countdownLabel;
  } else {
    label = 'Get Free Credits';
  }

  const handleBuy = () => {
    const from = `${location.pathname}${location.search || ''}${location.hash || ''}`;
    navigate('/credits', { state: { from } });
  };

  const isDisabled = loading || !isLive || !canClaim;

  return (
    <section className="creditsCard glassCard">
      <p className="creditsCard__eyebrow">Stockpile Bonus</p>
      <h4 className="creditsCard__title">Earn Free Bonuses</h4>
      <p className="creditsCard__copy">
        Collect a bonus or make a small purchase
        instantly. Does not affect active stream standings.
      </p>
      <div className="creditsCard__actions">
        <button
          type="button"
          className="creditsCard__primary"
          onClick={handleClick}
          disabled={isDisabled}
        >
          {label}
        </button>
        <button
          type="button"
          className="creditsCard__secondary"
          onClick={handleBuy}
          disabled={loading}
        >
          Purchase
        </button>
      </div>
    </section>
  );
}
