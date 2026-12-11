"""Check the staged Pages artifact, including links that work only in a local checkout."""
import json
from pathlib import Path
import sys
from urllib.parse import unquote, urljoin, urlsplit
from xml.etree import ElementTree

from bs4 import BeautifulSoup
from site_pages import SITE


def check(root):
    pages = {}
    titles, descriptions = set(), set()
    for file in root.rglob("index.html"):
        url = SITE + "/" + file.parent.relative_to(root).as_posix().strip(".")
        url = url.rstrip("/") + "/"
        doc = BeautifulSoup(file.read_text(), "html.parser")
        pages[url] = doc
        assert doc.html.get("lang") == "en" and len(doc.select("h1")) == 1, url
        assert [x.get("href") for x in doc.select('link[rel="canonical"]')] == [url], url
        title = doc.title.get_text(strip=True)
        desc = doc.select_one('meta[name="description"]')["content"]
        assert title and title not in titles and desc and desc not in descriptions, url
        titles.add(title)
        descriptions.add(desc)
        assert doc.select_one('meta[property="og:url"]')["content"] == url, url
        image = doc.select_one('meta[property="og:image"]')["content"]
        assert image.startswith(SITE + "/") and (root / urlsplit(image).path.lstrip("/")).is_file(), image
        assert doc.select_one('meta[name="twitter:image"]')["content"] == image, url
        graph = json.loads(doc.select_one('script[type="application/ld+json"]').string)["@graph"]
        assert graph[0]["url"] == url, url
    locations = [node.text for node in ElementTree.parse(root / "sitemap.xml").iterfind(".//{*}loc")]
    assert len(locations) == len(set(locations)) and set(locations) == set(pages), locations
    assert "Sitemap: " + SITE + "/sitemap.xml" in (root / "robots.txt").read_text()
    for url, doc in pages.items():
        for tag in doc.select("a[href], img[src], link[href]"):
            raw = tag.get("href", tag.get("src"))
            resolved = urlsplit(urljoin(url, raw))
            if resolved.netloc != urlsplit(SITE).netloc:
                continue
            path = unquote(resolved.path)
            file = root / path.lstrip("/")
            target = file / "index.html" if path.endswith("/") else file
            assert target.is_file(), f"{url} links to missing {raw}"
            page = pages.get(SITE + path)
            if resolved.fragment and page is not None:
                assert page.find(id=unquote(resolved.fragment)), f"{url} links to missing anchor {raw}"
    print(f"Verified SEO metadata, sitemap coverage and internal links for {len(pages)} HTML pages.")


if __name__ == "__main__":
    check(Path(sys.argv[1]))
