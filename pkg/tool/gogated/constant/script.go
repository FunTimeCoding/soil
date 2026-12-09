package constant

const PasskeyEnrolmentScript = `
(function() {
	var form = document.getElementById('%[1]s');
	if (!form) return;
	var failure = document.getElementById('%[2]s');
	if (!window.PublicKeyCredential || !PublicKeyCredential.parseCreationOptionsFromJSON) {
		form.querySelector('button').disabled = true;
		failure.textContent = 'This browser cannot add passkeys.';
		failure.hidden = false;
		return;
	}
	function answer(r) {
		if (r.ok) return r;
		var plain = (r.headers.get('Content-Type') || '').indexOf('text/plain') === 0;
		return (plain ? r.text() : Promise.resolve('')).then(function(t) {
			throw new Error(t.trim() || 'Adding the passkey failed (' + r.status + ')');
		});
	}
	form.addEventListener('submit', function(event) {
		event.preventDefault();
		failure.hidden = true;
		var name = form.elements['%[5]s'].value;
		fetch('%[3]s', {method: 'POST', credentials: 'same-origin'})
			.then(answer)
			.then(function(r) { return r.json(); })
			.then(function(o) {
				return navigator.credentials.create({
					publicKey: PublicKeyCredential.parseCreationOptionsFromJSON(o.publicKey)
				});
			})
			.then(function(c) {
				return fetch('%[4]s?%[5]s=' + encodeURIComponent(name), {
					method: 'POST',
					credentials: 'same-origin',
					headers: {'Content-Type': 'application/json'},
					body: JSON.stringify(c.toJSON())
				});
			})
			.then(answer)
			.then(function() { window.location.reload(); })
			.catch(function(e) {
				if (e.name === 'NotAllowedError') return;
				failure.textContent = e.message;
				failure.hidden = false;
			});
	});
})();
`

const PasskeyScript = `
(function() {
	var form = document.getElementById('%[1]s');
	var button = document.getElementById('%[6]s');
	if (!form || !button) return;
	if (!window.PublicKeyCredential || !PublicKeyCredential.parseRequestOptionsFromJSON) {
		button.hidden = true;
		return;
	}
	var failure = document.getElementById('%[2]s');
	var autofill = null;
	function ask(mediation, signal) {
		var locator = '%[3]s' + (mediation ? '?%[5]s=' + mediation : '');
		return fetch(locator, {method: 'POST', credentials: 'same-origin'})
			.then(function(r) {
				if (r.ok) return r.json();
				var plain = (r.headers.get('Content-Type') || '').indexOf('text/plain') === 0;
				return (plain ? r.text() : Promise.resolve('')).then(function(t) {
					throw new Error(t.trim() || 'Passkey sign-in failed (' + r.status + ')');
				});
			})
			.then(function(o) {
				var request = {
					publicKey: PublicKeyCredential.parseRequestOptionsFromJSON(o.publicKey)
				};
				if (mediation) request.mediation = mediation;
				if (signal) request.signal = signal;
				return navigator.credentials.get(request);
			})
			.then(function(c) {
				form.elements['%[4]s'].value = JSON.stringify(c.toJSON());
				form.submit();
			});
	}
	function show(e) {
		if (e.name === 'NotAllowedError' || e.name === 'AbortError') return;
		failure.textContent = e.message;
		failure.hidden = false;
	}
	if (PublicKeyCredential.isConditionalMediationAvailable) {
		PublicKeyCredential.isConditionalMediationAvailable().then(function(available) {
			if (!available) return;
			autofill = new AbortController();
			ask('conditional', autofill.signal).catch(show);
		});
	}
	button.addEventListener('click', function() {
		failure.hidden = true;
		if (autofill) {
			autofill.abort();
			autofill = null;
		}
		ask('', null).catch(show);
	});
})();
`
