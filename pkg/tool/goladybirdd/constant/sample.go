package constant

const FixturePage = `<title>Probe</title>
<button onclick="document.getElementById('out').textContent='clicked'">Press</button>
<label>Name <input id=i></label>
<p id=out>idle</p>`

const FixtureLinkPage = `<title>Home</title>
<a href="/next">Next</a>
<a href="/slow">Slow</a>
<button onclick="setTimeout(() => location.href = '/next', 50)">Later</button>`

const FixtureNextPage = `<title>Next</title><p>arrived</p>`
const FixtureLoginPage = `<title>Sign in</title><input id=mail><input id=pass type=password>`
const FixtureCookieTable = `CREATE TABLE Cookies (
  name TEXT, value TEXT,
  same_site INTEGER CHECK (same_site >= 0 AND same_site <= 3),
  creation_time INTEGER, last_access_time INTEGER, expiry_time INTEGER,
  domain TEXT, path TEXT,
  secure BOOLEAN, http_only BOOLEAN, host_only BOOLEAN, persistent BOOLEAN,
  partition_key TEXT NOT NULL DEFAULT ''
)`

const FixtureCookieTableWithoutDomain = `CREATE TABLE Cookies (name TEXT, value TEXT, host TEXT)`
const FixtureCookiePathInsert = `INSERT INTO Cookies (name, value, domain, path, persistent) VALUES ('bravo', '2', ?, ?, 1)`
const FixtureCookieInsert = `INSERT INTO Cookies (name, value, domain, path, persistent) VALUES ('alfa', '1', ?, '/', 1)`
