document.getElementById("btn").addEventListener("click", () => {
  const input = document.getElementById("input").value;
  const method = document.getElementById("reqType").value;
  const options = { method };
  if (method === "post") {
    options.body = document.getElementById("body").value;
  }

  fetch(input, options)
    .then((response) => response.text())
    .then((data) => console.log(data))
    .catch((error) => console.error("Error:", error));
});
