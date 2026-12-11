// The guided journeys of the help page. Each screenshot is taken from the demo box by
// scripts/help-captures.mjs, which names its files after the journey's id.

export type Audience = 'member' | 'coach' | 'desk' | 'manager';

export interface Shot {
    src: string;
    caption: string;
}

export interface Journey {
    id: string;
    title: string;
    audience: Audience[];
    feature?: string;
    summary: string;
    steps: string[];
    link?: string;
    shots: Shot[];
    demo?: Demo;
}

// An interactive demo recorded from the demo box by openshowcase (demos/<id>.flow.json, see the README).
export interface Demo {
    src: string;
    phone?: boolean;
}

const shot = (id: string, n: number, caption: string): Shot => ({
    src: `/aide/${id}-${n}.jpg`,
    caption,
});
const demo = (id: string, phone = false): Demo => ({ src: `/demos/${id}.openshowcase`, phone });

export const audiences: Record<Audience, string> = {
    member: 'Adhérent',
    coach: 'Coach',
    desk: 'Accueil',
    manager: 'Gérant',
};

export const journeys: Journey[] = [
    {
        id: 'inscrire',
        title: 'Comment inscrire un nouvel adhérent ?',
        audience: ['desk', 'manager'],
        summary: 'Créer sa fiche, lui vendre une formule et choisir comment il paie.',
        steps: [
            'Adhérents → « Nouveau compte » : nom, e-mail, téléphone. Il reçoit un e-mail de bienvenue avec un mot de passe provisoire.',
            'Sur sa fiche, « Ajouter une formule » : la formule, la date de début et le mode de paiement (carte, SEPA, espèces…).',
            'En SEPA, saisissez son IBAN sur la fiche (carte « Prélèvement SEPA ») : les prélèvements partent seuls à chaque échéance.',
        ],
        link: '/adherents',
        shots: [shot('inscrire', 1, 'La liste des adhérents'), shot('inscrire', 2, 'La fiche d’un adhérent')],
        demo: demo('inscrire'),
    },
    {
        id: 'planning',
        title: 'Comment préparer le planning et inscrire quelqu’un à un cours ?',
        audience: ['coach', 'desk', 'manager'],
        summary: 'Les modèles de semaine remplissent le planning ; chaque cours garde sa liste et sa file d’attente.',
        steps: [
            'Planning → Modèles : décrivez une semaine type (horaires, coach, places). Les cours sont créés à l’avance.',
            'Ouvrez un cours pour voir les inscrits et la file d’attente, ou ajoutez un adhérent à la main.',
            'Une place libérée passe au premier de la file d’attente, qui est prévenu.',
        ],
        link: '/planning',
        shots: [shot('planning', 1, 'Le planning de la semaine'), shot('planning', 2, 'Un cours et ses inscrits')],
        demo: demo('planning'),
    },
    {
        id: 'presences',
        title: 'Comment faire l’appel et gérer les absences ?',
        audience: ['coach', 'desk', 'manager'],
        feature: 'no_shows',
        summary: 'Le pointage marque les présents ; les absents non excusés sont décomptés.',
        steps: [
            'Les adhérents pointent eux-mêmes (QR code à l’accueil ou géolocalisation), ou le coach coche les présents dans le cours.',
            'Après le cours, les inscrits non pointés passent en absence.',
            'Une absence justifiée peut être levée depuis le cours ou la fiche de l’adhérent.',
        ],
        link: '/planning',
        shots: [shot('presences', 1, 'L’affiche du QR code de pointage')],
        demo: demo('presences'),
    },
    {
        id: 'paiements',
        title: 'Comment suivre les paiements et relancer les impayés ?',
        audience: ['desk', 'manager'],
        summary: 'Tous les encaissements au même endroit, et des relances automatiques pour les échecs.',
        steps: [
            'Paiements : filtrez par statut, période ou mode de paiement, et exportez en CSV pour la comptabilité.',
            'Un prélèvement refusé déclenche les relances : e-mails espacés, puis suspension des nouvelles réservations si rien n’est réglé.',
            'Un règlement encaissé arrête la relance.',
        ],
        link: '/paiements',
        shots: [shot('paiements', 1, 'Les paiements')],
    },
    {
        id: 'factures',
        title: 'Comment éditer une facture ou rembourser ?',
        audience: ['manager'],
        feature: 'invoices',
        summary: 'Une facture numérotée à chaque paiement, et un avoir pour chaque remboursement.',
        steps: [
            'Factures : chaque paiement réussi a sa facture, téléchargeable en PDF par vous et par l’adhérent.',
            'Pour rembourser, « Rembourser » sur la ligne du paiement : un avoir est émis pour le montant choisi.',
            'Paramètres → Facturation : raison sociale, SIRET et mentions qui figurent sur les factures.',
        ],
        link: '/factures',
        shots: [shot('factures', 1, 'Les factures')],
    },
    {
        id: 'boutique',
        title: 'Comment vendre à la boutique ?',
        audience: ['desk', 'manager'],
        feature: 'shop',
        summary: 'Boissons, textile, compléments : une vente rapide au comptoir, avec le stock tenu à jour.',
        steps: [
            'Boutique : ajoutez vos articles avec leur prix et leur stock.',
            'Une vente se fait en quelques clics, payée tout de suite ou portée sur le compte de l’adhérent.',
        ],
        link: '/boutique',
        shots: [shot('boutique', 1, 'La boutique')],
        demo: demo('boutique'),
    },
    {
        id: 'prospects',
        title: 'Comment suivre les prospects et les séances d’essai ?',
        audience: ['desk', 'manager'],
        feature: 'prospects',
        summary: 'De la demande d’essai à la première formule, sans perdre personne de vue.',
        steps: [
            'Le formulaire public « Essai » crée un prospect et réserve sa séance.',
            'Prospects : chaque contact a son étape, ses notes et une date de relance ; « À relancer aujourd’hui » montre ceux du jour.',
            'Paramètres : choisissez combien de séances d’essai une personne peut faire avant sa première formule.',
        ],
        link: '/prospects',
        shots: [shot('prospects', 1, 'Le suivi des prospects')],
    },
    {
        id: 'communication',
        title: 'Comment écrire aux adhérents ?',
        audience: ['manager'],
        summary: 'Les e-mails automatiques, les relances et le fil d’actualités.',
        steps: [
            'E-mails & relances : modifiez le texte de chaque e-mail automatique (bienvenue, rappel, échec de paiement…).',
            'Les relances écrivent d’elles-mêmes aux adhérents absents depuis longtemps ou dont la formule se termine.',
            'Feed : publiez une actualité, visible dans l’espace des adhérents.',
        ],
        link: '/emails',
        shots: [shot('communication', 1, 'Les modèles d’e-mails'), shot('communication', 2, 'Le fil d’actualités')],
        demo: demo('communication'),
    },
    {
        id: 'programmation',
        title: 'Comment programmer les WOD ?',
        audience: ['coach', 'manager'],
        feature: 'programming',
        summary: 'Le travail du jour, publié aux adhérents à l’heure choisie.',
        steps: [
            'Programmation : choisissez un jour, rédigez les parties de la séance et le type de score attendu.',
            'Bibliothèque… : partez d’un benchmark (Girls, Heroes, CrossFit Total) ou d’une séance gardée par la box ; un score sur un benchmark compte dans les records.',
            'Le thème (ex. « Jambes / tirage ») est visible avant le détail ; chaque type de cours peut ne dévoiler le WOD qu’après ses cours.',
            'Le tableau affiche le WOD en grand dans la salle.',
            'Les adhérents saisissent leur score ; le classement se fait tout seul.',
        ],
        link: '/programmation',
        shots: [shot('programmation', 1, 'La programmation de la semaine')],
    },
    {
        id: 'heures',
        title: 'Comment déclarer mes heures ?',
        audience: ['coach', 'manager'],
        feature: 'time_tracking',
        summary: 'Les cours donnés sont comptés seuls ; le reste se déclare en quelques secondes.',
        steps: [
            'Temps de travail : vos cours apparaissent d’eux-mêmes, ajoutez l’accueil, le ménage ou une réunion.',
            'Le gérant exporte les heures du mois pour la paie.',
        ],
        link: '/heures',
        shots: [shot('heures', 1, 'Le temps de travail')],
    },
    {
        id: 'statistiques',
        title: 'Comment suivre l’activité de la box ?',
        audience: ['manager'],
        feature: 'statistics',
        summary: 'Chiffre d’affaires, adhérents actifs, fidélité et remplissage des cours.',
        steps: [
            'Statistiques : choisissez la période ; chaque indicateur se compare à la précédente.',
            'Le tableau de bord du jour liste les cours, les impayés et les tâches à traiter.',
        ],
        link: '/statistiques',
        shots: [shot('statistiques', 1, 'Les statistiques'), shot('statistiques', 2, 'Le tableau de bord')],
    },
    {
        id: 'parametres',
        title: 'Comment régler la box et choisir les fonctionnalités ?',
        audience: ['manager'],
        summary: 'Les règles de réservation, l’apparence et les modules activés.',
        steps: [
            'Paramètres : délai d’annulation, ouverture des réservations, séances d’essai, couleurs et logo.',
            'Fonctionnalités : activez seulement ce dont la box se sert ; le reste disparaît des menus.',
            'Équipe : invitez les coachs et l’accueil, chacun avec son rôle.',
        ],
        link: '/parametres',
        shots: [shot('parametres', 1, 'Les fonctionnalités')],
    },
    {
        id: 'rgpd',
        title: 'Comment répondre à une demande RGPD ?',
        audience: ['manager'],
        summary: 'Exporter les données d’un adhérent, ou les effacer.',
        steps: [
            'Sur la fiche de l’adhérent, « Exporter ses données » télécharge tout ce que la box conserve sur lui.',
            '« Effacer ses données » anonymise la fiche ; les factures et paiements restent, sans nom ni coordonnées.',
            'Historique : chaque action sensible de l’équipe y est tracée.',
        ],
        link: '/historique',
        shots: [shot('rgpd', 1, 'L’historique des actions')],
    },
    {
        id: 'reserver',
        title: 'Comment réserver ou annuler un cours ?',
        audience: ['member'],
        summary: 'Le planning de la box, la file d’attente quand c’est complet.',
        steps: [
            'Planning : touchez un cours puis « Réserver ma place ». S’il est complet, « M’inscrire sur la liste d’attente » : vous serez prévenu si une place se libère.',
            'Pour annuler, ouvrez le cours puis « Annuler ma réservation ». Trop près du début, l’annulation est décomptée.',
        ],
        link: '/espace',
        shots: [shot('reserver', 1, 'Le planning'), shot('reserver', 2, 'Un cours')],
        demo: demo('reserver', true),
    },
    {
        id: 'pointer',
        title: 'Comment pointer en arrivant ?',
        audience: ['member'],
        feature: 'checkin',
        summary: 'Scannez le QR code de l’accueil, ou pointez sur place.',
        steps: ['Pointer : scannez l’affiche de la box, ou utilisez la géolocalisation si la box l’a activée.'],
        link: '/espace/checkin',
        shots: [shot('pointer', 1, 'Le pointage')],
    },
    {
        id: 'acheter',
        title: 'Comment acheter une formule en ligne ?',
        audience: ['member'],
        feature: 'online_sales',
        summary: 'Carte, carnet, abonnement ou séance d’essai, payés en ligne.',
        steps: [
            'Formules : choisissez, payez par carte ou prélèvement ; la formule est active tout de suite.',
            'Un code promo se saisit au moment du paiement.',
        ],
        link: '/espace/formules',
        shots: [shot('acheter', 1, 'Les formules')],
    },
    {
        id: 'perfs',
        title: 'Comment suivre mes performances ?',
        audience: ['member'],
        feature: 'performances',
        summary: 'Vos records par mouvement et vos scores aux WOD.',
        steps: [
            'Perfs : ajoutez une charge, un temps ou des répétitions ; un nouveau record est mis en avant.',
            'Sur le WOD du jour, saisissez votre score pour apparaître au classement.',
        ],
        link: '/espace/performances',
        shots: [shot('perfs', 1, 'Mes performances')],
        demo: demo('perfs', true),
    },
    {
        id: 'actus',
        title: 'Où voir les actualités et les photos ?',
        audience: ['member'],
        summary: 'Les nouvelles de la box et les photos des séances.',
        steps: ['Actus : les annonces de la box.', 'Photos : la galerie des séances et des événements.'],
        link: '/espace/actus',
        shots: [shot('actus', 1, 'Les actualités')],
    },
    {
        id: 'compte',
        title: 'Comment gérer mon compte et mes factures ?',
        audience: ['member'],
        summary: 'Coordonnées, formules, prochains cours et factures.',
        steps: [
            'Compte & factures : modifiez vos informations et votre mot de passe.',
            'Retrouvez vos prochains cours, vos formules et téléchargez vos factures.',
        ],
        link: '/espace/compte',
        shots: [shot('compte', 1, 'Mon compte')],
    },
];
