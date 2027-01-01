"""Ground truth for bench_w3.py: the metre each Chandomañjarī lakṣaṇa defines, by entry number, read from the
CC0 scan (`ebooks/chandomanjari`). The udāharaṇa that follows a lakṣaṇa must be named as that metre."""
SAMA = """
2.1 Śrī; 2.3 Strī; 2.5 Nārī; 2.7 Mṛgī; 2.9 Kanyā; 2.11 Satī; 2.13 Paṅkti; 2.15 Priyā; 2.17 Tanumadhyā;
2.19 Śaśivadanā; 2.21 Somarājī; 2.23 Vidyullekhā; 2.25 Madhumatī; 2.27 Kumāralalitā; 2.29 Madalekhā;
2.31 Citrapadā; 2.33 Māṇavaka; 2.35 Vidyunmālā; 2.37 Samānikā; 2.39 Pramāṇikā; 2.41 Gajagati;
2.43 Bhujagaśiśubhṛtā; 2.45 Maṇimadhya; 2.47 Bhujaṅgasaṅgatā; 2.49 Rukmavatī; 2.51 Mattā;
2.53 Tvaritagati; 2.55 Manoramā; 2.57 Indravajrā; 2.59 Upendravajrā; 2.68 Sumukhī; 2.82 Dodhaka;
2.70 Śālinī; 2.72 Vātormī; 2.74 Bhramaravilasita; 2.76 Anukūlā / Śrī / Mauktikamālā; 2.78 Rathoddhatā;
2.80 Svāgatā; 2.84 Moṭanaka; 2.86 Śyenī; 2.88 Candravartma; 2.90 Vaṃśastha; 2.92 Indravaṃśā;
2.98 Toṭaka; 2.106 Drutavilambita; 2.108 Pramuditavadanā / Mandākinī / Prabhā; 2.110 Kusumavicitrā;
2.94 Jaloddhatagati; 2.96 Bhujaṅgaprayāta; 2.100 Sragviṇī; 2.116 Maṇimālā; 2.104 Pramitākṣarā;
2.102 Vaiśvadevī; 2.118 Jaladharamālā; 2.114 Mālatī; 2.112 Tāmarasa; 2.130 Kṣamā / Candrikā;
2.120 Praharṣiṇī; 2.122 Rucirā; 2.124 Mattamayūra; 2.128 Mañjubhāṣiṇī / Prabodhitā;
2.134 Mañjubhāṣiṇī / Prabodhitā; 2.126 Caṇḍī; 2.132 Kalahaṃsa; 2.136 Mṛgendramukha; 2.138 Asambādhā;
2.142 Aparājitā; 2.144 Praharaṇakalikā; 2.140 Vasantatilakā; 2.148 Lolā; 2.146 Vāsantī;
2.150 Nāndīmukhī; 2.152 Śaśikalā / Srak / Maṇiguṇanikara; 2.154 Śaśikalā / Srak / Maṇiguṇanikara;
2.156 Śaśikalā / Srak / Maṇiguṇanikara; 2.158 Mālinī; 2.166 Candralekhā; 2.160 Līlākhela;
2.162 Vipinatilaka; 2.164 Tūṇaka; 2.168 Citrā; 2.172 Ṛṣabhagajavilasita; 2.180 Vāṇinī; 2.170 Citra;
2.174 Cakitā; 2.176 Pañcacāmara; 2.178 Madanalalitā; 2.182 Pravaralalita; 2.184 Acaladhṛti;
2.186 Garuḍaruta; 2.188 Śikhariṇī; 2.190 Pṛthvī; 2.192 Vaṃśapatrapatita; 2.196 Hariṇī;
2.194 Mandākrāntā; 2.198 Nardaṭaka / Kokilaka; 2.200 Nardaṭaka / Kokilaka; 2.202 Hāriṇī;
2.204 Bhārākrāntā; 2.206 Kusumitalatāvellitā; 2.208 Nandana; 2.210 Nārāca; 2.212 Citralekhā;
2.214 Śārdūlalalita; 2.216 Meghavisphūrjitā; 2.218 Chāyā; 2.220 Śārdūlavikrīḍita; 2.222 Surasā;
2.224 Phulladāman; 2.226 Suvadanā; 2.228 Gītikā; 2.230 Vṛtta; 2.232 Śobhā; 2.234 Sragdharā;
2.236 Sarasī; 2.238 Haṃsī; 2.240 Madirā; 2.242 Adritanayā / Aśvalalita; 2.244 Mattākrīḍā; 2.246 Tanvī;
2.248 Krauñcapadā; 2.250 Bhujaṅgavijṛmbhita
"""
ARDHASAMA = """
3.1 Upacitra; 3.3 Vegavatī; 3.5 Hariṇaplutā; 3.7 Aparavaktra; 3.9 Puṣpitāgrā; 3.11 Viyoginī / Sundarī
"""
VISAMA = """
4.3 Udgatā; 4.5 Saurabhaka; 4.7 Lalita
"""


def udaharanas():
    """{record id: metre name} for the 131 labelled examples; `A / B` are synonyms of one pattern."""
    out = {}
    for table in (SAMA, ARDHASAMA, VISAMA):
        for item in table.replace("\n", " ").split(";"):
            number, name = item.strip().split(" ", 1)
            chapter, verse = number.split(".")
            out[f"cm-{int(chapter):02d}-{int(verse) + 1:03d}"] = name
    return out
