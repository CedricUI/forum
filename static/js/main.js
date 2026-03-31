document.addEventListener("DOMContentLoaded", () => {
    const popup = document.getElementById("postPopup");
    const openBtn = document.getElementById("openPostPopup");
    const closeBtn = document.getElementById("closePostPopup");

    if (openBtn && popup) {
        openBtn.onclick = () => {
            popup.style.display = "flex";
        };
    }

    if (closeBtn && popup) {
        closeBtn.onclick = () => {
            popup.style.display = "none";
        };
    }

    if (popup) {
        popup.onclick = (e) => {
            if (e.target === popup) {
                popup.style.display = "none";
            }
        };
    }

    const categorySelect = document.getElementById("category");
    const newCategoryGroup = document.getElementById("new-category-group");
    const newCategoryInput = document.getElementById("new-category");

    if (categorySelect && newCategoryGroup && newCategoryInput) {
        categorySelect.addEventListener("change", () => {
            if (categorySelect.value === "new") {
                newCategoryGroup.style.display = "block";
                newCategoryInput.required = true;
            } else {
                newCategoryGroup.style.display = "none";
                newCategoryInput.required = false;
                newCategoryInput.value = "";
            }
        });
    }
});