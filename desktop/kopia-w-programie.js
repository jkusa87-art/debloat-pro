/* Phone Backup wbudowany w Debloat Pro: powrót zawsze na widoku, start od kroku „Połączenie”, teksty bez przeglądarki. */
(function () {
  'use strict';
  Object.assign(PL, { tag: 'Zdjęcia, filmy, pliki, kontakty, aplikacje i WhatsApp – prosto na dysk komputera, kablem, bez chmury. Przywracanie na ten sam albo nowy telefon.', i1a: 'Debugowanie USB pozwala komputerowi czytać i zapisywać pliki w telefonie oraz wydawać mu polecenia (ADB).', i1b: 'Telefon dopuszczony w Debloat Pro nie zapyta ponownie o zgodę.', foot: 'Phone Backup by Paker. Darmowy – wszystko dzieje się między tym komputerem a telefonem.' });
  Object.assign(EN, { tag: 'Photos, videos, files, contacts, apps and WhatsApp – straight to your computer’s disk, by cable, without the cloud. Restore to the same or a new phone.', i1a: 'USB debugging lets a computer read and write files on the phone and send it commands (ADB).', i1b: 'A phone already allowed in Debloat Pro will not ask for permission again.', foot: 'Phone Backup by Paker. Free – everything happens between this computer and the phone.' });
  applyLang();
  var bar = document.querySelector('nav.steps .wrap'), b = $('bBack'); b.classList.add('pri', 'sm'); b.style.flex = 'none'; bar.insertBefore(b, bar.firstChild); /* przyklejony pasek kroków */
  requestAnimationFrame(function () { $('krok2').scrollIntoView(); });
})();
