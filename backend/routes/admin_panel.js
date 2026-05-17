function getCookie(name) {
  const value = document.cookie.split('; ').find(row => row.startsWith(name + '='));
  return value ? value.split('=')[1] : '';
}

function handleSubmit(id, url) {
  document.getElementById(id).addEventListener('submit', function(e) {
    e.preventDefault();
    const csrf = getCookie('csrf_token');
    const formData = new FormData(this);
    fetch(url, {
      method: 'POST',
      headers: {'X-CSRF-Token': csrf},
      body: formData,
      credentials: 'include'
    }).then(resp => {
      if (resp.redirected) {
        window.location = resp.url;
      } else {
        resp.json().then(data => alert(data.error || 'Request failed'));
      }
    });
  });
}

function loadSongSearchStatus() {
  const statusNode = document.getElementById('songSearchStatus');
  if (!statusNode) return;

  fetch('/admin/song-search/status', {
    credentials: 'include'
  }).then(resp => {
    if (!resp.ok) {
      throw new Error('Failed to load song search status');
    }
    return resp.json();
  }).then(data => {
    statusNode.textContent = data.enabled ? 'Enabled' : 'Disabled';
  }).catch(() => {
    statusNode.textContent = 'Unavailable';
  });
}

function loadRandomSongRequest() {
  const statusNode = document.getElementById('randomSongRequestStatus');
  const detailsNode = document.getElementById('randomSongRequestDetails');
  const trackNode = document.getElementById('randomSongRequestTrack');
  const artistNode = document.getElementById('randomSongRequestArtist');
  const albumNode = document.getElementById('randomSongRequestAlbum');
  const userNode = document.getElementById('randomSongRequestUser');

  if (!statusNode || !detailsNode || !trackNode || !artistNode || !albumNode || !userNode) return;

  statusNode.textContent = 'Loading...';
  detailsNode.hidden = true;

  fetch('/admin/song-requests/random', {
    credentials: 'include'
  }).then(resp => {
    if (resp.status === 404) {
      return resp.json().then(data => ({ empty: true, error: data.error }));
    }
    if (!resp.ok) {
      throw new Error('Failed to load random song request');
    }
    return resp.json();
  }).then(data => {
    if (data.empty) {
      statusNode.textContent = data.error || 'No song requests available';
      detailsNode.hidden = true;
      return;
    }

    trackNode.textContent = data.trackName;
    artistNode.textContent = data.artistName;
    albumNode.textContent = data.albumName;
    userNode.textContent = data.userName;
    statusNode.textContent = '';
    detailsNode.hidden = false;
  }).catch(() => {
    statusNode.textContent = 'Unavailable';
    detailsNode.hidden = true;
  });
}

const randomSongRequestRefresh = document.getElementById('randomSongRequestRefresh');
if (randomSongRequestRefresh) {
  randomSongRequestRefresh.addEventListener('click', loadRandomSongRequest);
}

handleSubmit('eventForm', '/admin/event');
handleSubmit('payoutForm', '/admin/payout');
handleSubmit('endNowForm', '/admin/event/end-now');
handleSubmit('endSoonForm', '/admin/event/end-soon');
handleSubmit('addTimeForm', '/admin/event/add-time');
handleSubmit('startStreamSessionForm', '/admin/stream-session/start');
handleSubmit('endStreamSessionForm', '/admin/stream-session/end');
handleSubmit('enableSongSearchForm', '/admin/song-search/enable');
handleSubmit('disableSongSearchForm', '/admin/song-search/disable');
loadSongSearchStatus();
