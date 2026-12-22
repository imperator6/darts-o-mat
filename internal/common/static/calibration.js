// Calibration uses pixels in the original frame, even when the browser scales it.
const frame = document.querySelector("form#frame img");
frame?.addEventListener("click", (event) => {
    const rect = frame.getBoundingClientRect();
    const form = frame.closest("form");
    form.elements["click.x"].value = (event.clientX - rect.left) * frame.naturalWidth / rect.width;
    form.elements["click.y"].value = (event.clientY - rect.top) * frame.naturalHeight / rect.height;
    form.submit();
});
