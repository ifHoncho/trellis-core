// On a phone the chapter list starts folded.
document.addEventListener("DOMContentLoaded", function () {
  var d = document.querySelector(".toc details");
  if (d && window.matchMedia("(max-width: 860px)").matches) d.removeAttribute("open");
});
