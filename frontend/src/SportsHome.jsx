import { useEffect, useMemo, useRef, useState } from "react";
import api from "./api";
import "./App.css";
import TopBalances from "./components/TopBalances.jsx";
import Logo from "./components/Logo.jsx";
import HeaderAuthButtons from "./components/HeaderAuthButtons.jsx";
import FeaturedEventCard, {
  getFeaturedEventMetrics,
} from "./components/FeaturedEventCard.jsx";
import { SPORTS } from "./constants/sports.js";
import SupportFooter from "./components/SupportFooter.jsx";
import TopWins from "./components/TopWins.jsx";
import GetCreditsButton from "./components/GetCreditsButton.jsx";
import StreamStandings from "./components/StreamStandings.jsx";
import { useAuthDispatch, useAuthState } from "./context/AuthContext";
import useMyBets from "./hooks/useMyBets";
import useFeaturedEventStream, {
  FEATURED_STREAM_KEY,
} from "./hooks/useFeaturedEventStream";
import { formatDollars } from "./utils/money";
import {
  clearStreamReconnecting,
  useStreamReconnecting,
} from "./utils/liveStreams";

const MY_BETS_STREAM_KEY = "mybets";
const SPOTIFY_SEARCH_DEBOUNCE_MS = 300;
const SPOTIFY_SEARCH_LIMIT = 10;
const SONG_REQUEST_COST = 50;

const normalizeSpotifyItem = (item) => ({
  spotifyTrackId: item.spotifyTrackId,
  name: item.name,
  artists: Array.isArray(item.artists) ? item.artists.filter(Boolean) : [],
  albumName: item.albumName || "",
  imageUrl: item.imageUrl || null,
  externalUrl: item.externalUrl || "",
});

const formatSpotifyDetails = (track) => {
  const artistLabel = track.artists.join(", ");
  if (artistLabel && track.albumName) {
    return `${artistLabel} · ${track.albumName}`;
  }
  return artistLabel || track.albumName || "Unknown release";
};

function SportsHome() {
  const { loggedIn, balance } = useAuthState();
  const dispatch = useAuthDispatch();
  const [isHowToWinOpen, setIsHowToWinOpen] = useState(false);
  const [homeBetAmount, setHomeBetAmount] = useState("10");
  const [homeMessage, setHomeMessage] = useState(null);
  const [isSubmittingBet, setIsSubmittingBet] = useState(false);
  const [songQuery, setSongQuery] = useState("");
  const [debouncedSongQuery, setDebouncedSongQuery] = useState("");
  const [songResults, setSongResults] = useState([]);
  const [songSearchError, setSongSearchError] = useState(null);
  const [isSongSearchLoading, setIsSongSearchLoading] = useState(false);
  const [isSongResultsOpen, setIsSongResultsOpen] = useState(false);
  const [selectedSong, setSelectedSong] = useState(null);
  const [songRequestQuantity, setSongRequestQuantity] = useState("1");
  const [isSubmittingSongRequest, setIsSubmittingSongRequest] = useState(false);
  const [songRequestMessage, setSongRequestMessage] = useState(null);
  const [songRequestError, setSongRequestError] = useState(null);
  const messageTimeoutRef = useRef(null);
  const previousWinnerStateRef = useRef({ eventId: null, eventType: null, winner: null });
  const lastBalanceRefreshKeyRef = useRef(null);
  const latestSongSearchRequestRef = useRef(0);
  const suppressNextSongSearchRef = useRef(false);
  const isFeaturedReconnecting = useStreamReconnecting(FEATURED_STREAM_KEY);
  const isMyBetsReconnecting = useStreamReconnecting(MY_BETS_STREAM_KEY);
  const {
    featuredEvent,
    featuredEventType,
    featuredError,
    featuredTimeLeft,
    isFeaturedLoading,
    isTwitchLive,
    songSearchEnabled,
  } = useFeaturedEventStream();

  useEffect(() => {
    if (!isHowToWinOpen) {
      return undefined;
    }

    const originalOverflow = document.body.style.overflow;
    document.body.style.overflow = "hidden";

    const handleKeyDown = (event) => {
      if (event.key === "Escape") {
        setIsHowToWinOpen(false);
      }
    };

    document.addEventListener("keydown", handleKeyDown);
    return () => {
      document.removeEventListener("keydown", handleKeyDown);
      document.body.style.overflow = originalOverflow;
    };
  }, [isHowToWinOpen]);

  const openHowToWin = () => setIsHowToWinOpen(true);
  const closeHowToWin = () => setIsHowToWinOpen(false);
  const showHomeMessage = (text, duration = 3000) => {
    setHomeMessage(text);
    if (messageTimeoutRef.current) {
      clearTimeout(messageTimeoutRef.current);
    }
    messageTimeoutRef.current = setTimeout(() => setHomeMessage(null), duration);
  };

  useEffect(() => () => clearTimeout(messageTimeoutRef.current), []);

  useEffect(() => {
    if (!loggedIn || !songSearchEnabled) {
      latestSongSearchRequestRef.current += 1;
      suppressNextSongSearchRef.current = false;
      setSongQuery("");
      setDebouncedSongQuery("");
      setSongResults([]);
      setSongSearchError(null);
      setIsSongSearchLoading(false);
      setIsSongResultsOpen(false);
      setSelectedSong(null);
      setSongRequestQuantity("1");
      setIsSubmittingSongRequest(false);
      setSongRequestMessage(null);
      setSongRequestError(null);
    }
  }, [loggedIn, songSearchEnabled]);

  useEffect(() => {
    if (suppressNextSongSearchRef.current) {
      suppressNextSongSearchRef.current = false;
      latestSongSearchRequestRef.current += 1;
      setDebouncedSongQuery("");
      setSongResults([]);
      setSongSearchError(null);
      setIsSongSearchLoading(false);
      setIsSongResultsOpen(false);
      return undefined;
    }

    const trimmedQuery = songQuery.trim();

    if (trimmedQuery.length < 2) {
      latestSongSearchRequestRef.current += 1;
      setDebouncedSongQuery("");
      setSongResults([]);
      setSongSearchError(null);
      setIsSongSearchLoading(false);
      setIsSongResultsOpen(false);
      return undefined;
    }

    const timeout = setTimeout(() => {
      setDebouncedSongQuery(trimmedQuery);
    }, SPOTIFY_SEARCH_DEBOUNCE_MS);

    return () => clearTimeout(timeout);
  }, [songQuery]);

  useEffect(() => {
    if (!loggedIn || !songSearchEnabled || debouncedSongQuery.length < 2) {
      return undefined;
    }

    const requestId = latestSongSearchRequestRef.current + 1;
    latestSongSearchRequestRef.current = requestId;
    setIsSongSearchLoading(true);
    setSongSearchError(null);
    setIsSongResultsOpen(true);

    api
      .get("/spotify/search", {
        params: {
          q: debouncedSongQuery,
          limit: SPOTIFY_SEARCH_LIMIT,
        },
      })
      .then((response) => {
        if (latestSongSearchRequestRef.current !== requestId) {
          return;
        }

        const items = Array.isArray(response?.data?.items)
          ? response.data.items.map(normalizeSpotifyItem)
          : [];

        setSongResults(items);
        setSongSearchError(null);
      })
      .catch((error) => {
        if (latestSongSearchRequestRef.current !== requestId) {
          return;
        }

        console.error(error);
        setSongResults([]);
        setSongSearchError(
          error?.response?.data?.error || "Could not load songs right now.",
        );
      })
      .finally(() => {
        if (latestSongSearchRequestRef.current === requestId) {
          setIsSongSearchLoading(false);
        }
      });

    return undefined;
  }, [debouncedSongQuery, loggedIn, songSearchEnabled]);

  const { totalPool } = getFeaturedEventMetrics(featuredEvent);
  const featuredEventForPosition = featuredEvent?.id ? featuredEvent : null;
  const myBets = useMyBets(
    loggedIn,
    featuredEventForPosition,
    featuredEventForPosition?.sport,
    dispatch,
    featuredEventType
  );
  const eventFinal = Boolean(featuredEvent && featuredEvent.endTime <= Date.now());
  const winner = featuredEvent?.winner || null;
  const hasWinner = Boolean(winner && winner !== "TBD");
  const isDraw = hasWinner && winner === "Draw";
  const showReconnectBanner =
    isFeaturedReconnecting || (isMyBetsReconnecting && featuredEventType === "active");

  useEffect(() => {
    const currentEventId = featuredEvent?.id ?? null;
    const currentWinnerRaw = featuredEvent?.winner ?? null;
    const normalizedWinner =
      currentWinnerRaw && currentWinnerRaw !== "TBD" ? currentWinnerRaw : null;
    const previous = previousWinnerStateRef.current;
    const isSameEvent = previous.eventId != null && previous.eventId === currentEventId;
    const previousResolved = Boolean(previous.winner && previous.winner !== "TBD");
    const transitionedToResolved = isSameEvent && !previousResolved && Boolean(normalizedWinner);

    if (loggedIn && transitionedToResolved) {
      const refreshKey = `${currentEventId}:${normalizedWinner}`;
      if (lastBalanceRefreshKeyRef.current !== refreshKey) {
        lastBalanceRefreshKeyRef.current = refreshKey;
        api
          .get("/session")
          .then((sessionRes) => {
            dispatch({
              type: "UPDATE_BALANCE",
              balance: sessionRes.data.balance,
            });
          })
          .catch((error) => {
            console.error(error);
          });
      }
    }

    previousWinnerStateRef.current = {
      eventId: currentEventId,
      eventType: featuredEventType,
      winner: currentWinnerRaw,
    };
  }, [featuredEvent?.id, featuredEvent?.winner, featuredEventType, loggedIn, dispatch]);

  const positionRows = useMemo(
    () =>
      Object.values(
        (myBets || []).reduce((acc, bet) => {
          const oddsKey = bet.odds ?? null;
          const key = `${bet.side}-${oddsKey ?? "no-odds"}`;
          if (!acc[key]) {
            acc[key] = { side: bet.side, odds: oddsKey, amount: 0, payout: 0 };
          }
          acc[key].amount += bet.amount;
          acc[key].payout += bet.payout;
          return acc;
        }, {})
      ),
    [myBets]
  );

  const handleHomeBetAmountChange = (event) => {
    const { value } = event.target;

    if (value === "") {
      setHomeBetAmount("");
      return;
    }

    if (/^\d+$/.test(value)) {
      setHomeBetAmount(value);
      return;
    }

    showHomeMessage("Please enter a valid whole dollar amount.");
  };

  const handleSongQueryChange = (event) => {
    suppressNextSongSearchRef.current = false;
    const nextValue = event.target.value;
    setSongQuery(nextValue);
    setSongSearchError(null);
    setSelectedSong(null);
    setSongRequestQuantity("1");
    setSongRequestMessage(null);
    setSongRequestError(null);

    if (nextValue.trim().length >= 2) {
      setIsSongResultsOpen(true);
      return;
    }

    setSongResults([]);
    setIsSongResultsOpen(false);
  };

  const clearSongSearch = () => {
    suppressNextSongSearchRef.current = false;
    latestSongSearchRequestRef.current += 1;
    setSongQuery("");
    setDebouncedSongQuery("");
    setSongResults([]);
    setSongSearchError(null);
    setIsSongSearchLoading(false);
    setIsSongResultsOpen(false);
    setSelectedSong(null);
    setSongRequestQuantity("1");
    setSongRequestMessage(null);
    setSongRequestError(null);
  };

  const handleSongSelection = (track) => {
    suppressNextSongSearchRef.current = true;
    setSelectedSong(track);
    setSongQuery(`${track.name} - ${track.artists.join(", ")}`);
    setDebouncedSongQuery("");
    setSongResults([]);
    setSongSearchError(null);
    setIsSongSearchLoading(false);
    setIsSongResultsOpen(false);
    setSongRequestQuantity("1");
    setSongRequestMessage(null);
    setSongRequestError(null);
  };

  const handleSongRequestQuantityChange = (event) => {
    setSongRequestQuantity(event.target.value);
    setSongRequestMessage(null);
    setSongRequestError(null);
  };

  const showSongEmptyState =
    loggedIn &&
    debouncedSongQuery.length >= 2 &&
    !isSongSearchLoading &&
    !songSearchError &&
    songResults.length === 0;
  const parsedSongRequestQuantity = Number(songRequestQuantity);
  const isSongRequestQuantityValid =
    Number.isInteger(parsedSongRequestQuantity) && parsedSongRequestQuantity > 0;
  const songRequestTotalCost = isSongRequestQuantityValid
    ? parsedSongRequestQuantity * SONG_REQUEST_COST
    : SONG_REQUEST_COST;
  const canAffordSongRequest = isSongRequestQuantityValid && balance >= songRequestTotalCost;
  const songRequestQuantityError =
    songRequestQuantity.trim() === ""
      ? "Enter how many times to submit this track."
      : !isSongRequestQuantityValid
        ? "Quantity must be a positive whole number."
        : null;
  const songRequestAffordabilityError =
    !songRequestQuantityError && !canAffordSongRequest
      ? `You need 🧇${songRequestTotalCost} in your stockpile to submit this request.`
      : null;

  const handleSongSubmit = async () => {
    if (
      !selectedSong ||
      !loggedIn ||
      !songSearchEnabled ||
      isSubmittingSongRequest ||
      !isSongRequestQuantityValid ||
      !canAffordSongRequest
    ) {
      return;
    }

    setIsSubmittingSongRequest(true);
    setSongRequestMessage(null);
    setSongRequestError(null);

    try {
      const response = await api.post("/song-requests", {
        ...selectedSong,
        quantity: parsedSongRequestQuantity,
      });
      const defaultMessage =
        parsedSongRequestQuantity === 1
          ? "Song request submitted"
          : `Submitted ${parsedSongRequestQuantity} song requests`;
      setSongRequestMessage(response?.data?.message || defaultMessage);
      if (typeof response?.data?.balance === "number") {
        dispatch({
          type: "UPDATE_BALANCE",
          balance: response.data.balance,
        });
      }
    } catch (error) {
      console.error(error);
      setSongRequestError(
        error?.response?.data?.error || "Failed to submit song request.",
      );
    } finally {
      setIsSubmittingSongRequest(false);
    }
  };

  const handleHomeBet = async (side) => {
    if (!featuredEvent || featuredEventType !== "active") {
      return;
    }
    if (!loggedIn) {
      showHomeMessage("You must log in to start cookin'.");
      return;
    }

    const amount = Number(homeBetAmount);
    if (!Number.isInteger(amount) || amount <= 0) {
      showHomeMessage("Please enter a valid whole dollar amount greater than 0.");
      return;
    }

    setIsSubmittingBet(true);
    try {
      await api.post(`/bet?eventId=${featuredEvent.id}`, { side, amount });
      showHomeMessage(`Wager placed on ${side} for 🧇${amount}.`);

      const sessionRes = await api.get("/session");
      dispatch({
        type: "UPDATE_BALANCE",
        balance: sessionRes.data.balance,
      });
    } catch (error) {
      console.error(error);
      showHomeMessage(error.response?.data?.error || "Failed to place bet.");
    } finally {
      setIsSubmittingBet(false);
    }
  };

  return (
    <div className="appShell">
      <div className="appShell__backdrop" aria-hidden="true" />
      <div className="container homePage">
        {showReconnectBanner && (
          <p className="liveStatusBanner" role="status">
            Reconnecting to live updates...
          </p>
        )}
        <header className="appHeader homePage__header">
          <Logo />
          <div className="appHeader__actions">
            <HeaderAuthButtons />
          </div>
        </header>
        {homeMessage && <div className="message">{homeMessage}</div>}

        <div className="homeLayout">
          <section className="homeMain">
            <div className="homeHero glassCard">
              <p className="homeHero__eyebrow">Stream Status</p>
              <h1 className="homeHero__title">
                {isTwitchLive
                  ? "🧇 AuzzyWaffles is live! 🧇"
                  : "AuzzyWaffles is offline. 😢"}
              </h1>
              <p className="homeHero__copy">
                {isTwitchLive
                  ? "Participate below and become one of the stream's top wafflers! 🏆"
                  : "Tune in next time to become one of the stream's top wafflers! 🏆"}
              </p>
              {songSearchEnabled && (
                <div className="songRequestSearch">
                  <div className="songRequestSearch__header">
                    <p className="songRequestSearch__eyebrow">Music Roulette</p>
                    <p className="songRequestSearch__copy">
                      Search Spotify’s catalog and submit tracks to be chosen at random to play on stream.
                      The more times a track is submitted, the higher chances it will be picked!
                      Does not affect stream standings.
                    </p>
                  </div>
                  {loggedIn ? (
                    <div className="songRequestSearch__body">
                      <label htmlFor="song-request-search" className="songRequestSearch__label">
                        Search songs or artists
                      </label>
                      <div className="songRequestSearch__inputWrap">
                        <input
                          id="song-request-search"
                          type="text"
                          className="songRequestSearch__input"
                          value={songQuery}
                          onChange={handleSongQueryChange}
                          onFocus={() => {
                            if (songQuery.trim().length >= 2 || songResults.length > 0) {
                              setIsSongResultsOpen(true);
                            }
                          }}
                          placeholder="Start typing..."
                          autoComplete="off"
                        />
                        {songQuery !== "" && (
                          <button
                            type="button"
                            className="songRequestSearch__clear"
                            onClick={clearSongSearch}
                            aria-label="Clear song search"
                          >
                            X
                          </button>
                        )}
                      </div>
                      <div className="songRequestSearch__feedback" aria-live="polite">
                        {isSongSearchLoading && (
                          <p className="songRequestSearch__status">Searching Spotify...</p>
                        )}
                        {!isSongSearchLoading && songSearchError && (
                          <p className="songRequestSearch__error">{songSearchError}</p>
                        )}
                      </div>
                      {isSongResultsOpen && (
                        <div className="songRequestSearch__results" role="listbox">
                          {songResults.map((track) => (
                            <button
                              key={track.spotifyTrackId}
                              type="button"
                              className="songRequestSearch__result"
                              onClick={() => handleSongSelection(track)}
                            >
                              {track.imageUrl ? (
                                <img
                                  src={track.imageUrl}
                                  alt=""
                                  className="songRequestSearch__art"
                                />
                              ) : (
                                <div
                                  className="songRequestSearch__art songRequestSearch__art--placeholder"
                                  aria-hidden="true"
                                />
                              )}
                              <span className="songRequestSearch__meta">
                                <span className="songRequestSearch__name">{track.name}</span>
                                <span className="songRequestSearch__details">
                                  {formatSpotifyDetails(track)}
                                </span>
                              </span>
                            </button>
                          ))}
                          {showSongEmptyState && (
                            <p className="songRequestSearch__empty">No song matches yet.</p>
                          )}
                        </div>
                      )}
                      {selectedSong && (
                        <div className="songRequestSearch__selected">
                          <div className="songRequestSearch__selectedRow">
                            <div className="songRequestSearch__selectedDetails">
                              <p className="songRequestSearch__selectedLabel">Selected Track</p>
                              <p className="songRequestSearch__selectedTitle">
                                {selectedSong.name}{" "}
                                <span className="songRequestSearch__selectedArtists">
                                  by {selectedSong.artists.join(", ")}
                                </span>
                              </p>
                              <p className="songRequestSearch__selectedAlbum">
                                {selectedSong.albumName}
                              </p>
                              {selectedSong.externalUrl && (
                                <a
                                  href={selectedSong.externalUrl}
                                  target="_blank"
                                  rel="noopener noreferrer"
                                  className="songRequestSearch__link"
                                >
                                  View on Spotify
                                </a>
                              )}
                            </div>
                            <div className="songRequestSearch__actions">
                              <label
                                htmlFor="song-request-quantity"
                                className="songRequestSearch__quantityLabel"
                              >
                                Quantity
                              </label>
                              <input
                                id="song-request-quantity"
                                type="number"
                                min="1"
                                step="1"
                                inputMode="numeric"
                                className="songRequestSearch__quantityInput"
                                value={songRequestQuantity}
                                onChange={handleSongRequestQuantityChange}
                              />
                              <button
                                type="button"
                                className="songRequestSearch__submit"
                                onClick={handleSongSubmit}
                                disabled={
                                  isSubmittingSongRequest ||
                                  !isSongRequestQuantityValid ||
                                  !canAffordSongRequest
                                }
                              >
                                {isSubmittingSongRequest
                                  ? "Submitting..."
                                  : `Submit Track · 🧇${songRequestTotalCost}`}
                              </button>
                            </div>
                          </div>
                          {songRequestQuantityError && (
                            <p className="songRequestSearch__error">{songRequestQuantityError}</p>
                          )}
                          {songRequestAffordabilityError && (
                            <p className="songRequestSearch__error">
                              {songRequestAffordabilityError}
                            </p>
                          )}
                          {songRequestMessage && (
                            <p className="songRequestSearch__success">{songRequestMessage}</p>
                          )}
                          {songRequestError && (
                            <p className="songRequestSearch__error">{songRequestError}</p>
                          )}
                        </div>
                      )}
                    </div>
                  ) : (
                    <p className="songRequestSearch__locked">
                      Log in with Twitch to search and pick songs for the stream.
                    </p>
                  )}
                </div>
              )}
              <div className="howToWinPrompt">
                <a
                  href="https://www.twitch.tv/auzzywaffles"
                  className="howToWinPrompt__button howToWinPrompt__link"
                  target="_blank"
                  rel="noopener noreferrer"
                >
                  Twitch
                </a>
                <a
                  href="https://www.youtube.com/@AuzzyWaffles"
                  className="howToWinPrompt__button howToWinPrompt__link"
                  target="_blank"
                  rel="noopener noreferrer"
                >
                  YouTube
                </a>
                <button
                  type="button"
                  className="howToWinPrompt__button"
                  onClick={openHowToWin}
                >
                  How to Win
                </button>
              </div>
            </div>

            <FeaturedEventCard
              className="glassCard"
              featuredEvent={featuredEvent}
              featuredEventType={featuredEventType}
              featuredError={featuredError}
              featuredTimeLeft={featuredTimeLeft}
              isFeaturedLoading={isFeaturedLoading}
              footer={
                <>
                  {featuredEvent && featuredEventType === "active" && (
                    <div className="featuredEvent__actions">
                      <div className="featuredEvent__betForm">
                        <label htmlFor="home-bet-amount" className="featuredEvent__betLabel">
                          Wager Amount (🧇)
                        </label>
                        <input
                          id="home-bet-amount"
                          type="text"
                          inputMode="numeric"
                          className="featuredEvent__betInput"
                          value={homeBetAmount}
                          onChange={handleHomeBetAmountChange}
                          placeholder="10"
                        />
                        <div className="featuredEvent__betButtons">
                          {featuredEvent.sideA && (
                            <button
                              type="button"
                              className="featuredEvent__betButton"
                              onClick={() => handleHomeBet(featuredEvent.sideA)}
                              disabled={isSubmittingBet}
                            >
                              Predict {featuredEvent.sideA}
                            </button>
                          )}
                          {featuredEvent.sideB && (
                            <button
                              type="button"
                              className="featuredEvent__betButton"
                              onClick={() => handleHomeBet(featuredEvent.sideB)}
                              disabled={isSubmittingBet}
                            >
                              Predict {featuredEvent.sideB}
                            </button>
                          )}
                        </div>
                        {!loggedIn && (
                          <p className="featuredEvent__betHint">
                            Log in to start playing!
                          </p>
                        )}
                      </div>
                    </div>
                  )}

                  {featuredEvent && loggedIn && (
                    <section className="featuredEvent__position">
                      <h3>Predictions</h3>
                      {positionRows.length === 0 ? (
                        <p>No predictions. 😩</p>
                      ) : (
                        <ul>
                          {eventFinal && (
                            hasWinner ? (
                              (() => {
                                const total = myBets.reduce((sum, bet) => {
                                  if (isDraw) {
                                    return sum;
                                  }
                                  return sum + (bet.side === winner ? bet.payout - bet.amount : -bet.amount);
                                }, 0);
                                const sign = total > 0 ? "+" : total < 0 ? "-" : "";
                                return (
                                  <li key="total">
                                    Net Return: {sign}
                                    🧇{(Math.abs(total))}
                                  </li>
                                );
                              })()
                            ) : (
                              <li key="total">Net Return: TBD</li>
                            )
                          )}
                          {positionRows.map((row) => {
                            const sideLabel =
                              row.odds != null
                                ? `${row.side} (${row.odds > 0 ? "+" : ""}${row.odds})`
                                : row.side;
                            if (eventFinal && hasWinner) {
                              if (isDraw) {
                                return (
                                  <li key={`${row.side}-${row.odds ?? "no-odds"}`}>
                                    {sideLabel} - {formatDollars(row.amount)} → Refunded
                                  </li>
                                );
                              }
                              if (row.side === winner) {
                                return (
                                  <li key={`${row.side}-${row.odds ?? "no-odds"}`}>
                                    {sideLabel} - 🧇{(row.amount)} → Payout:{" "}
                                    🧇{(row.payout)}
                                  </li>
                                );
                              }
                              return (
                                <li key={`${row.side}-${row.odds ?? "no-odds"}`}>
                                  {sideLabel} - {formatDollars(row.amount)} → Loss
                                </li>
                              );
                            }
                            return (
                              <li key={`${row.side}-${row.odds ?? "no-odds"}`}>
                                {sideLabel} - 🧇{(row.amount)} → To Win:{" "}
                                🧇{(row.payout - row.amount)}
                              </li>
                            );
                          })}
                        </ul>
                      )}
                    </section>
                  )}
                </>
              }
            />

            <StreamStandings />

          </section>

          <aside className="homeAside">
            {loggedIn && <GetCreditsButton />}
            <TopBalances />
            <TopWins />
          </aside>
        </div>

        <SupportFooter />
      </div>

      {isHowToWinOpen && (
        <div
          className="howToWinModal"
          role="dialog"
          aria-modal="true"
          aria-labelledby="how-to-win-heading"
          onClick={closeHowToWin}
        >
          <div
            className="howToWinModal__content glassCard"
            onClick={(event) => event.stopPropagation()}
          >
            <header className="howToWinModal__header">
              <h2 id="how-to-win-heading">How to Win</h2>
            </header>
            <p className="howToWinModal__intro">
              Watch AuzzyWaffles live on Twitch or YouTube and predict what happens next!
            </p>
            <ol className="howToWinModal__steps">
              <li>
                <strong>Login with Twitch.</strong> First-time logins receive a 🧇1,000 
                bonus! Earn an additional 🧇1,000 when AuzzyWaffles starts a new stream, 
                and an additional 🧇250 every 15 minutes!
              </li>
              <li>
                <strong>Predict and watch the odds move.</strong> Wager your 🧇 stockpile
                by placing your prediction on the active event! Payout multipliers shift as
                more players back each side—the fewer winners there are, the larger
                each share becomes.
              </li>
              <li>
                <strong>Get more 🧇 when you’re right.</strong> When the event settles,
                the pool is split among winners in proportion to their stakes and
                balances are updated automatically. Whoever earns the most during the stream wins!
              </li>
            </ol>
            <button
              type="button"
              className="howToWinModal__cta"
              onClick={closeHowToWin}
            >
              Start Winning
            </button>
          </div>
        </div>
      )}

    </div>
  );
}

export default SportsHome;
export { SPORTS };
