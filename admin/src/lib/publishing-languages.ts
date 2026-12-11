import { languageName } from './language-name';

const codes = `aa ab ae af ak am an ar as av ay az ba be bg bh bi bm bn bo br bs ca ce ch co cr cs cu cv cy da de dv dz ee el en eo es et eu fa ff fi fj fo fr fy ga gd gl gn gu gv ha he hi ho hr ht hu hy hz ia id ie ig ii ik io is it iu ja jv ka kg ki kj kk kl km kn ko kr ks ku kv kw ky la lb lg li ln lo lt lu lv mg mh mi mk ml mn mr ms mt my na nb nd ne ng nl nn no nr nv ny oc oj om or os pa pi pl ps pt qu rm rn ro ru rw sa sc sd se sg si sk sl sm sn so sq sr ss st su sv sw ta te tg th ti tk tl tn to tr ts tt tw ty ug uk ur uz ve vi vo wa wo xh yi yo za zh zu
de-at de-ch en-au en-ca en-gb en-us es-es es-mx fr-ca fr-fr pt-br pt-pt sr-cyrl sr-latn zh-hans zh-hant`.split(/\s+/);
const english = new Intl.DisplayNames(['en'], { type: 'language', fallback: 'none' });

export function searchKey(value: string) {
	return value.toLowerCase().normalize('NFD').replace(/\p{M}/gu, '').replaceAll('ı', 'i');
}

function option(code: string) {
	const label = languageName(code);
	return { code, label, search: searchKey([label, english.of(code), code].join(' ')) };
}

export const publishingLanguages = codes.map(option).sort((a, b) => a.label.localeCompare(b.label));

export function matchingLanguages(query: string) {
	const term = searchKey(query.trim());
	const matches = publishingLanguages.filter(item => item.search.includes(term));
	// Keep valid regional variants available even when they are outside the starter list.
	if (/^[a-z]{2,3}(?:-[a-z0-9]{2,8})*$/.test(term) && !matches.some(item => item.code === term)) {
		try {
			if (english.of(term.split('-')[0]) && Intl.getCanonicalLocales(term).length) matches.push(option(term));
		} catch { /* An incomplete tag can still match by name. */ }
	}
	return matches;
}
