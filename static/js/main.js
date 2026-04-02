document.addEventListener("DOMContentLoaded", () => {

    // document.getElementById() cherche dans le HTML la balise qui a cet id=""
    // On stocke le résultat dans une constante pour pouvoir l'utiliser plus bas
    const popup = document.getElementById("postPopup");        // La fenêtre popup
    const openBtn = document.getElementById("openPostPopup");  // Le bouton pour ouvrir
    const closeBtn = document.getElementById("closePostPopup"); // Le bouton pour fermer

    // On vérifie que ces deux éléments existent bien dans le HTML
    // Si l'un d'eux est introuvable, il vaut "null" et le code planterait sans ce if
    if (openBtn && popup) {
        // .onclick est une propriété : on lui assigne une fonction () => {}
        // Cette fonction s'exécutera automatiquement à chaque clic sur openBtn
        openBtn.onclick = () => {
            // .style.display modifie directement le CSS de l'élément
            // "flex" = visible (équivalent à écrire display: flex en CSS)
            popup.style.display = "flex";
            // document.body.style.overflow bloque le scroll de la page
            // "hidden" = l'utilisateur ne peut plus faire défiler la page derrière le popup
            document.body.style.overflow = "hidden";
        };
    }

    if (closeBtn && popup) {
        closeBtn.onclick = () => {
            // "none" = invisible (équivalent à écrire display: none en CSS)
            popup.style.display = "none";
            // "" = valeur vide, ce qui rétablit le comportement par défaut du scroll
            document.body.style.overflow = "";
        };
    }

    if (popup) {
        // On écoute les clics sur le popup lui-même (le fond semi-transparent)
        // "e" est l'objet événement, il contient les infos sur le clic
        popup.onclick = (e) => {
            // e.target est l'élément HTML précis sur lequel la souris a cliqué
            // Si c'est exactement le popup (le fond) et pas un élément à l'intérieur...
            if (e.target === popup) {
                popup.style.display = "none"; // ...on ferme le popup
                document.body.style.overflow = ""; // ...et on rétablit le scroll
            }
        };
    }

    // On récupère les trois éléments liés à la sélection de catégorie
    const categorySelect = document.getElementById("category");             // Le <select>
    const newCategoryGroup = document.getElementById("new-category-group"); // Le bloc contenant le champ
    const newCategoryInput = document.getElementById("new-category");        // Le <input> texte

    if (categorySelect && newCategoryGroup && newCategoryInput) {
        // addEventListener("change", ...) écoute chaque changement de valeur du <select>
        // Chaque fois que l'utilisateur choisit une option différente, la fonction s'exécute
        categorySelect.addEventListener("change", () => {

            // .value contient la valeur de l'option actuellement sélectionnée dans le <select>
            // On compare cette valeur à la chaîne "new"
            if (categorySelect.value === "new") {
                newCategoryGroup.style.display = "block"; // On affiche le bloc (display: block en CSS)
                newCategoryInput.required = true;         // .required = true rend le champ obligatoire dans le formulaire HTML
            } else {
                newCategoryGroup.style.display = "none";  // On cache le bloc
                newCategoryInput.required = false;        // Le champ n'est plus obligatoire
                newCategoryInput.value = "";              // .value = "" vide le contenu du champ texte
            }
        });
    }

    // --- Menu burger ---

    // On récupère le bouton qui affiche le nom de l'utilisateur et le menu déroulant
    const burgerBtn = document.getElementById("burgerBtn");
    const burgerMenu = document.getElementById("burgerMenu");

    // On vérifie que ces deux éléments existent bien dans le HTML
    if (burgerBtn && burgerMenu) {
        // Au clic sur le bouton, on bascule l'affichage du menu
        // "e" est l'objet événement, il contient les infos sur le clic
        burgerBtn.onclick = (e) => {
            // e.stopPropagation() empêche le clic de "remonter" jusqu'au document
            // Sans ça, le listener sur document (plus bas) recevrait aussi ce clic
            // et fermerait le menu aussitôt qu'il vient de s'ouvrir
            e.stopPropagation();

            // .classList.toggle() ajoute la classe "open" si elle est absente, la retire si elle est présente
            // C'est le CSS de .burger-menu.open { display: block } qui rend le menu visible
            burgerMenu.classList.toggle("open");
        };

        // On écoute les clics sur toute la page
        // Si l'utilisateur clique n'importe où en dehors du menu, on le ferme
        document.addEventListener("click", () => {
            // .classList.remove() retire la classe "open" du menu
            // Sans la classe "open", le CSS repasse le menu en display: none
            burgerMenu.classList.remove("open");
        });
    }

});