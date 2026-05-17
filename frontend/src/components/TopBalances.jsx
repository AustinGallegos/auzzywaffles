import { useEffect, useState } from 'react';
import api from '../api';
import { useAuthState } from '../context/AuthContext';
import { formatDollars } from '../utils/money';

const PAGE_SIZE = 10;

export default function TopBalances() {
  const { loggedIn } = useAuthState();
  const [leaders, setLeaders] = useState([]);
  const [yourRank, setYourRank] = useState(null);
  const [yourBalance, setYourBalance] = useState(null);
  const [error, setError] = useState(null);
  const [page, setPage] = useState(0);
  const [requestedPage, setRequestedPage] = useState(0);
  const [refreshNonce, setRefreshNonce] = useState(0);
  const [hasMore, setHasMore] = useState(false);
  const [isLoading, setIsLoading] = useState(false);

  useEffect(() => {
    setError(null);
    setIsLoading(true);
    let isCurrent = true;
    api
      .get('/top-balances', {
        params: { page: requestedPage, limit: PAGE_SIZE },
      })
      .then((res) => {
        if (!isCurrent) return;
        const leadersData = res.data.leaders ?? [];
        setLeaders(leadersData);
        setHasMore(Boolean(res.data.hasMore));
        setPage(requestedPage);
        if (
          typeof res.data.yourRank === 'number' &&
          typeof res.data.yourBalance === 'number'
        ) {
          setYourRank(res.data.yourRank);
          setYourBalance(res.data.yourBalance);
        }
        setIsLoading(false);
      })
      .catch((err) => {
        if (!isCurrent) return;
        console.error(err);
        setError('Unable to load top stockpiles.');
        setHasMore(false);
        setIsLoading(false);
        setRequestedPage(page);
      });

    return () => {
      isCurrent = false;
    };
  }, [requestedPage, refreshNonce]);

  useEffect(() => {
    if (!loggedIn) {
      setYourRank(null);
      setYourBalance(null);
    }
  }, [loggedIn]);

  const refresh = () => {
    if (isLoading) return;
    setRefreshNonce((nonce) => nonce + 1);
  };

  if (error)
    return (
      <section className="leaderboardCard topBalancesLeaderboard glassCard">
        <div className="leaderboardCard__header">
          <div className="leaderboardCard__headerText">
            <h2>Top Stockpiles</h2>
            <p className="leaderboardCard__subtitle">Among All Wafflers</p>
          </div>
          <button
            type="button"
            className="leaderboardRefreshButton"
            aria-label="Refresh Top Stockpiles"
            onClick={refresh}
            disabled={isLoading}
          >
            <span
              className={`leaderboardRefreshButton__icon ${isLoading ? "leaderboardRefreshButton__icon--spinning" : ""}`}
              aria-hidden="true"
            >
              ↻
            </span>
          </button>
        </div>
        <p className="leaderboardCard__error">{error}</p>
      </section>
    );

  if (leaders.length === 0) return null;

  const hasPrev = page > 0;
  const offsetRank = page * PAGE_SIZE;

  const goToPage = (nextPage) => {
    if (isLoading || nextPage === requestedPage) return;
    setRequestedPage(nextPage);
  };

  return (
    <section className="leaderboardCard topBalancesLeaderboard glassCard">
      <div className="leaderboardCard__header">
        <div className="leaderboardCard__headerText">
          <h2>Top Stockpiles</h2>
          <p className="leaderboardCard__subtitle">Among All Wafflers</p>
        </div>
        <button
          type="button"
          className="leaderboardRefreshButton"
          aria-label="Refresh Top Stockpiles"
          onClick={refresh}
          disabled={isLoading}
        >
          <span
            className={`leaderboardRefreshButton__icon ${isLoading ? "leaderboardRefreshButton__icon--spinning" : ""}`}
            aria-hidden="true"
          >
            ↻
          </span>
        </button>
      </div>
      <ol className="leaderboardCard__list">
        {leaders.map((l, idx) => (
          <li key={`${l.username}-${idx}`} className="leaderboardCard__item">
            <span className="leaderboardCard__rank">
              #{(offsetRank + idx + 1).toLocaleString('en-US')}
            </span>
            <span className="leaderboardCard__name">{l.username}</span>
            <span className="leaderboardCard__value">{formatDollars(l.balance)}</span>
          </li>
        ))}
      </ol>
      {(hasPrev || hasMore) && (
        <div className="pagination">
          {hasPrev && (
            <button
              aria-label="previous page"
              disabled={isLoading}
              onClick={() => goToPage(Math.max(0, page - 1))}
            >
              ←
            </button>
          )}
          {hasMore && (
            <button
              aria-label="next page"
              disabled={isLoading}
              onClick={() => goToPage(page + 1)}
            >
              →
            </button>
          )}
        </div>
      )}
      {loggedIn && yourRank !== null && yourBalance !== null && (
        <div className="leaderboardCard__meta">
          <span>Your Rank</span>
          <span>
            #{yourRank.toLocaleString('en-US')} · {formatDollars(yourBalance)}
          </span>
        </div>
      )}
    </section>
  );
}
