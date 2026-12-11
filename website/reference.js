const search = document.querySelector('#route-search');
const groups = [...document.querySelectorAll('.route-group')];
const count = document.querySelector('#route-count');
const endpoints = [...document.querySelectorAll('.endpoint')];
document.querySelector('.ref-search').hidden = false;

search.addEventListener('input', () => {
  const words = search.value.toLowerCase().trim().split(/\s+/);
  let matches = 0;
  for (const endpoint of endpoints) {
    endpoint.hidden = !words.every(word => endpoint.dataset.search.includes(word));
    if (!endpoint.hidden) matches++;
  }
  for (const group of groups) group.hidden = !group.querySelector('.endpoint:not([hidden])');
  count.textContent = matches === 1 ? '1 endpoint' : matches + ' endpoints';
});

function openLinkedEndpoint() {
  const endpoint = document.getElementById(location.hash.slice(1));
  if (endpoint?.matches('.endpoint')) endpoint.open = true;
}
window.addEventListener('hashchange', openLinkedEndpoint);
openLinkedEndpoint();
