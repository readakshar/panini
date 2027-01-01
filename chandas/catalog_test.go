package chandas

import (
	"strconv"
	"strings"
	"testing"
)

// One verse per metre whose yati a treatise states: its own definition, or the example after it.
var yatiFixtures = [...]string{
	"Vidyunmālā|4|मो मो गो गो विद्युन्माला",
	"Bhujagaśiśubhṛtā|7|भुजगशिशुभृता नौ मः",
	"Halamukhī|3|रान्नसाविह हलमुखी",
	"Rukmavatī|5|रुक्मवती सा यत्र भमस्गाः",
	"Mattā|4|ज्ञेया मत्ता मभसगसृष्टा",
	"Paṇava|5|म्नौ य्गौ चेति पणवनामेदम्",
	"Upasthitā|2|तो जौ गुरुणेयमुपस्थिता",
	"Śālinī|4|मात् तौ गौ चेत् शालिनी वेदलोकैः",
	"Vātormī|4|वातोर्मीयं गदिता म्भौ तगौ गः",
	"Bhramaravilasita|4|मो गो नौ गो भ्रमरविलसिता",
	"Anukūlā|5|स्यादनुकूला भतनगगाश्चेत्",
	"Candravartma|4|चन्द्रवर्त्म निगदन्ति रनभसैः",
	"Puṭa|8|मुनिशरविरतिर्नौ म्यौ पुटोऽयम्",
	"Pramuditavadanā|7|न न र र घटिता तु मन्दाकिनी",
	"Kusumavicitrā|6|न य सहितौ न्यौ कुसुमविचित्रा",
	"Jaloddhatagati|6|जसौ जसयुतौ जलोद्धतगतिः",
	"Maṇimālā|6|त्यौ त्यौ मणिमाला छिन्ना गुहवक्त्रैः",
	"Vaiśvadevī|5|वाणाश्वैश्छिन्ना वैश्वदेवी ममौ यौ",
	"Jaladharamālā|4|मो भः स्मौ चेज्जलधरमालाऽब्ध्यन्त्यैः",
	"Kṣamā|7|ननततगुरुभिश्चन्द्रिकाऽश्वर्त्तुभिः",
	"Praharṣiṇī|3|त्र्याशाभिर्मनजरगाः प्रहर्षिणीयम्",
	"Rucirā|4|जभौ सजौ गिति रुचिरा चतुर्ग्रहैः",
	"Mattamayūra|4|वेदै रन्ध्रैर्म्तौ यसगा मत्तमयूरम्",
	"Asambādhā|5|मो गौ नौ मश्चेच्छरनवभिरसम्बाधा",
	"Aparājitā|7|ननरसलघुगैः स्वरैरपराजिता",
	"Praharaṇakalikā|7|ननभनलगिति प्रहरणकलिका",
	"Lolā|7|द्विःसप्तच्छिदि लोला म्सौ म्भौ गौ चरणे चेत्",
	"Nāndīmukhī|7|स्वरभिदि यदि नौ तौ च नान्दीमुखी गौ",
	"Mālinī|8|ननमयययुतेयं मालिनी भोगिलोकैः",
	"Elā|5|सजना नयौ शरदशयतिरियमेला",
	"Candralekhā|7|म्रौ मो यौ चेद्भवेयुः सप्ताष्टकैश्चन्द्रलेखा",
	"Ṛṣabhagajavilasita|7|भ्रत्रिनगैः स्वरात् खमृषभगजविलसितम्",
	"Cakitā|8|भात् समतनगैरष्टच्छेदे स्यादिह चकिता",
	"Madanalalitā|4,10|म्भौ नो म्नौ गो मदनललिता वेदैः षडृतुभिः",
	"Śikhariṇī|6|रसै रुद्रैश्छिन्ना यमनसभला गः शिखरिणी",
	"Pṛthvī|8|जसौ जसयला वसुग्रहयतिश्च पृथ्वी गुरुः",
	"Vaṃśapatrapatita|10|दिङ्मुनि वंशपत्रपतितं भरनभनलगैः",
	"Hariṇī|6,10|नसमरसला गः षड्वेदैर्हयैर्हरिणी मता",
	"Mandākrāntā|4,10|मन्दाक्रान्ताऽम्बुधिरसनगैर्मो भनौ गौ ययुग्मम्",
	"Hāriṇī|4,10|वेदर्त्वश्वैर्मभनमयला गश्चेत् तदा हारिणी",
	"Bhārākrāntā|4,10|भाराक्रान्ता मभनरसला गुरुः श्रुतिषड्हयैः",
	"Kusumitalatāvellitā|5,11|स्याद्भूतर्त्वश्वैः कुसुमितलतावेल्लिता म्तौ नयौ यौ",
	"Nandana|11|नजभजरैस्तु रेफसहितैः शिवैर्हयैर्नन्दनम्",
	"Śārdūlalalita|12|मः सो जः सतसा दिनेश ऋतुभिः शार्दूलललितम्",
	"Meghavisphūrjitā|6,12|रसर्त्वश्वैर्य्मौ न्सौ ररगुरुयुतौ मेघविस्फूर्जिता स्यात्",
	"Chāyā|6,12|भवेत् सैव च्छाया तयुगगयुता स्यात् द्वादशान्ते यदा",
	"Śārdūlavikrīḍita|12|सूर्याश्वैर्मसजस्तताः सगुरवः शार्दूलविक्रीडितम्",
	"Surasā|7,14|म्रौ भ्नौ यो नो गुरुश्चेत् स्वरमुनिकरणैराह सुरसाम्",
	"Phulladāman|5,12|मो गौ नौ तौ गौ शरहयतुरगैः फुल्लदाम प्रसिद्धम्",
	"Suvadanā|7,14|ज्ञेया सप्ताश्वषड्भिर्मरभनययुता भ्लौ गः सुवदना",
	"Śobhā|6,13|रसाश्वाश्वैः शोभा नयुगगजठरा मेघविस्फूर्जिता चेत्",
	"Sragdharā|7,14|म्रभ्नैर्यानां त्रयेण त्रिमुनियतियुता स्रग्धरा कीर्त्तितेयम्",
	"Haṃsī|8|मौ गौ नाश्चत्वारो गो गो वसुभुवनयतिरिति भवति हंसी",
	"Bhadraka|10|भ्रौ नरना रनावथ गुरुर्दिगर्कविरमं हि भद्रकमिदम्",
	"Adritanayā|11|नजभजभा जभौ लघुगुरू बुधैस्तु गदितेयमद्रितनया",
	"Mattākrīḍā|8,13|मत्ताक्रीडं वस्विष्वाशायति मयुगगयुगमनुलघुगुरुभिः",
	"Tanvī|5,12|भूतमुनीनैर्यतिरिह भतनाः स्भौ भनयाश्च यदि भवति तन्वी",
	"Krauñcapadā|5,10,18|क्रौञ्चपदा स्याद् भो मसभाश्चेदिषुशरवसुमुनियतिरिनलघुगैः",
	"Bhujaṅgavijṛmbhita|8,19|वस्वीशाश्वैश्छेदोपेतं ममतननयुगरसलगैर्भुजङ्गविजृम्भितम्",
	"Apavāha|9,15,21|मो नाः षट् सगगिति यदि नवरसरसशरयतियुतमपवाहाख्यम्",
}

// Aṣṭādhyāyī sūtras of thirteen syllables and more: prose is never forced into a metre.
var proseSutras = [...]string{
	"अकृच्छ्रे प्रियसुखयोरन्यतरस्याम्",
	"तद्धितार्थोत्तरपदसमाहारे च",
	"वृकज्येष्ठाभ्यां तिल्तातिलौ च च्छन्दसि",
	"गोत्रान्तेवासिमाणवब्राह्मणेषु क्षेपे",
	"विभाषा धातौ संभावनवचने ऽयदि",
	"पादशतस्य संख्यादेर्वीप्सायां वुन् लोपश्च",
	"न रपरसृपिसृजिस्पृशिस्पृहिसवनादीनाम्",
	"मन्क्तिन्व्याख्यानशयनासनस्थानयाजकादिक्रीताः",
	"करणे च स्तोकाल्पकृच्छ्रकतिपयस्यासत्त्ववचनस्य",
	"पद्दन्नोमास्हृन्निशसन्यूषन्दोषन्यकञ्छकनुदन्नासञ्छस्प्रभृतिषु",
}

func classical(text string) MeterMatch {
	return AnalyzeMeterOpts(text, MeterOpts{})
}

func TestCatalogIsSound(t *testing.T) {
	padas := map[string]bool{}
	var weights []byte
	for q := 1; q < SamaMax+1; q++ {
		for i := SamaStart[q]; i < SamaStart[q+1]; i++ {
			ganas := RowField(Sama[i], 1, '|')
			if ganas != RowGanas(i) || GanaLen(ganas) != q {
				t.Fatalf("row %d: ganas %s", i, ganas)
			}
			weights = weights[:0]
			for j := 0; j < len(ganas); j++ {
				weights = append(weights, ganaWeights(ganas[j])...)
			}
			padas[string(weights)] = true
			if got := SamaRow(string(weights), false); got != i { // no row hides another
				t.Fatalf("row %d hidden by %d", i, got)
			}
			for _, y := range strings.Split(RowField(Sama[i], 2, '|'), ",") {
				if y != "" {
					if n, err := strconv.Atoi(y); err != nil || n <= 0 || n >= q {
						t.Fatalf("row %d: yati %q", i, y)
					}
				}
			}
		}
		if SamaStart[q]+SamaCore[q] > SamaStart[q+1] {
			t.Fatalf("core of %d", q)
		}
	}
	if len(padas) != len(Sama) || SamaStart[27] != len(Sama) {
		t.Fatalf("%d padas, start %d, %d rows", len(padas), SamaStart[27], len(Sama))
	}
}

func TestTreatiseVersesByName(t *testing.T) {
	withYati := 0
	for _, row := range Sama {
		if RowField(row, 2, '|') != "" {
			withYati++
		}
	}
	if withYati != len(yatiFixtures) {
		t.Fatalf("%d rows with yati, %d fixtures", withYati, len(yatiFixtures))
	}
	for _, f := range yatiFixtures {
		m := AnalyzeMeterOpts(RowField(f, 2, '|'), MeterOpts{Verse: true})
		if m.Name != RowField(f, 0, '|') || !m.Exact {
			t.Errorf("%s: got %s %v", f, m.Name, m.Exact)
		}
		if m.Yati != RowField(f, 1, '|') || m.YatiSource != "treatise" {
			t.Errorf("%s: yati %s %s", f, m.Yati, m.YatiSource)
		}
	}
}

func TestProseStaysUnknown(t *testing.T) {
	for _, s := range proseSutras {
		if got := classical(s).Name; got != "Unknown" {
			t.Errorf("%s: %s", s, got)
		}
	}
}

// Counting syllables names a metre in the Veda only.
func TestCountsAreExactInTheVedaAlone(t *testing.T) {
	const text = "अग्निमीळे पुरोहितं यज्ञस्य देवमृत्विजम् । होतारं रत्नधातमम् ॥"
	v := AnalyzeMeter(text)
	if !v.Exact || v.Kind != MeterKindVedicCount {
		t.Fatalf("%+v", v)
	}
	c := classical(text)
	if c.Exact || c.Kind != MeterKindVedicCount || c.Name != v.Name {
		t.Fatalf("%+v", c)
	}
}

func TestSlokasOfAnyLength(t *testing.T) {
	seven := classical("प्रतिध्वनिर्वियत्शब्दो वायौ वीसीति शब्दनम् । अनुष्णाशीतसंस्पर्शो वह्नौ भुगुभुगुध्वनिः । उष्णस्पर्शः प्रभारूपं जले चुलुचुलुध्वनिः । शीतस्पर्शः शुक्लरूपं रसो माधुर्य्यमीरितम् । भूमौ कडकडाशब्दः काठिन्यं स्पर्श इष्यते । नीलादिकं चित्ररूपं मधुराम्लादिको रसः । सुरभीतरगन्धौ द्वौ गुणाः सम्यग् विवेचिताः")
	if !seven.Exact || seven.Kind != MeterKindSloka || seven.Name != "Anuṣṭubh / Śloka (7 half-verses)" {
		t.Fatalf("%+v", seven)
	}
	// 48 syllables, the second half verse at fault: not a Jagatī.
	faulty := classical("काकीमुद्रां साधयित्वा पूरयेदुदरं मरुत् । धारयेदर्द्धयामन्तु चालयेदधोवर्त्मना । एषा धौतिः परागोप्या न प्रकाश्या कदाचन")
	if faulty.Exact || faulty.Name != "Anuṣṭubh / Śloka (6 pādas)" || len(faulty.Defects) != 1 || faulty.Defects[0].Pada != 4 {
		t.Fatalf("%+v", faulty)
	}
}

func TestUnlikeAndRepeatingPadas(t *testing.T) {
	texts := [...]string{
		"मुरवैरिवपुस्तनुतां मुदं हेमनिभांशुकचन्दनलिप्तम् । गगनं चपलामिलितं यथा शारदनीरधरैरुपचित्रम्",
		"अथ वासवस्य वचनेन रुचिरवदनस्त्रिलोचनम् । क्लान्तिरहितमभिराधयितुं विधिवत् तपांसि विदधे धनञ्जयः",
		"मूर्ध्नि चारुचम्पकस्रजा सलीलवेष्टनं लसल्लवङ्गचारुचन्द्रिका कचेषु कर्णयोरशोकपुष्पमञ्जरीवतंसको गले च कान्तकेशरोपक्लृप्तदाम । फुल्लनागकेशरादिपुष्परेणुरूपणं तनौ विचित्रमित्युपात्तवेष एष केशवः पुनातु वः स्वपुष्पभूषितः स मूर्त्तिमानिवागतो मधुर्विहर्त्तुमत्र",
		"इत्थं तत्त्वविवेकं विधाय विधिवन्मनः समाधाय । विगलितसंसृतिबन्धः प्राप्नोति परं पदं नरो न चिरात्",
		"घुसृणेन मदेन चर्चितं तव यन्निन्दति राधिके कुचम् । मुदमातनुतेऽत्र पाकिमं वै तालीयमिदं फलं हरेः",
		"पुनातु भक्तिरच्युता सदाऽच्युताङ्घ्रिपद्मयोः । श्रुतिस्मृतिप्रमाणिका भवाम्बुराशितारिका",
	}
	names := [...]string{"Upacitra", "Udgatā", "Aśokapuṣpamañjarī (daṇḍaka)", "Gīti", "Vaitālīya", "Pramāṇikā"}
	kinds := [...]MeterKind{MeterKindArdhasama, MeterKindVisama, MeterKindDandaka, MeterKindMatra, MeterKindMatra, MeterKindSama}
	for i, s := range texts {
		m := classical(s)
		if !m.Exact || m.Name != names[i] || m.Kind != kinds[i] {
			t.Errorf("%d: %s %v %s", i, m.Name, m.Exact, MeterKindName(m.Kind))
		}
	}
	if alt := classical(texts[5]).Alt; alt != "Anuṣṭubh / Śloka" {
		t.Errorf("alt %q", alt)
	}
}

// An Indravajrā pāda among Śālinī ones is no declared mixture: the name stands, the verdict is not exact.
func TestUndeclaredMixturesAreNotExact(t *testing.T) {
	var pat []byte
	formulae := "ttjggmttggmttggmttgg"
	for i := 0; i < len(formulae); i++ {
		pat = append(pat, ganaWeights(formulae[i])...)
	}
	m := MeterMatch{Syllables: len(pat)}
	if !MatchSamaVerse(&m, string(pat), nil, false, true) {
		t.Fatal("no match")
	}
	if m.Exact || m.Name != "Upajāti" || m.Kind != MeterKindUpajatiMisra {
		t.Fatalf("%+v", m)
	}
}

func TestFaultsAreLocated(t *testing.T) {
	// A long vowel in the third pāda (syllable 6) of a Vaṃśastha.
	v := classical("प्रचण्डसूर्यः स्पृहणीयचन्द्रमाः सदावगाहक्षतवारिसंचयः । दिनान्तरम्योऽभ्यूपशान्तमन्मथो निदाघकालोऽयमुपागतः प्रिये")
	if v.Exact || v.Name != "Vaṃśastha" || len(v.Defects) != 1 || v.Defects[0] != (MeterDefect{3, 6}) {
		t.Fatalf("%+v", v)
	}
	// A syllable too many in the third of four Triṣṭubh pādas.
	u := classical("प्रसार्य्य पादौ भुवि दण्डरूपौ करौ च पृष्ठे धृतपादयुग्मम् । कृत्वा धनुस्तुल्यपरिवर्त्तिताङ्गं निगद्य योगी धनुरासनं तत्")
	if u.Exact || u.Name != "Upajāti" || len(u.Defects) == 0 || u.Defects[0] != (MeterDefect{3, 8}) {
		t.Fatalf("%+v", u)
	}
}

func TestLicencesAndVocalicL(t *testing.T) {
	hr := classical("सितेषु हर्म्येषु निशासु योषितां सुखप्रसुप्तानि मुखानि चन्द्रमाः । विलोक्य नूनं भृशमुत्सुकश्चिरं निशाक्षये याति ह्रियेव पाण्डुताम्")
	if !hr.Exact || hr.Name != "Vaṃśastha" || len(hr.Licenses) != 1 || hr.Licenses[0] != "prahre" {
		t.Fatalf("%+v", hr)
	}
	kl := classical("प्रह्वामरमौलौ रत्नोपलक्लृप्ते जातप्रतिबिम्बा शोणा मणिमाला । गोविन्दपदाब्जे राजी नखराणाम् आस्तां मम चित्ते ध्वान्तं शमयन्ती")
	if !kl.Exact || kl.Name != "Maṇimālā" || len(kl.Licenses) != 0 {
		t.Fatalf("%+v", kl)
	}
}

// A verse of two equal halves in syllables of the given weights.
func ofWeights(h string) MeterMatch {
	var text []byte
	for n := range 2 {
		for _, w := range []byte(h) {
			if w == 'G' {
				text = append(text, "का "...)
			} else {
				text = append(text, "क "...)
			}
		}
		if n == 0 {
			text = append(text, "। "...)
		} else {
			text = append(text, "॥"...)
		}
	}
	return classical(string(text))
}

// The mātrās of a pāda do not make its metre: a Vaitālīya has no eight laghus before the cadence and joins no even
// mātrā to the next (Chandomañjarī 6.23) but in its varieties, and an Āryāgīti ends in two gurus (6.21).
func TestMoraicMetresKeepTheirRules(t *testing.T) {
	for _, c := range []struct {
		weights, name string
		is            bool
	}{
		{"GGLLGLGLGGGGLLGLGLG", "Vaitālīya", true},
		{"LLLLLLGLGLGLLLLLLLLGLGLG", "Vaitālīya", false},
		{"LGGLGLGLGGGGLLGLGLG", "Vaitālīya", false},
		{"LGLGGLGLGGGGLLGLGLG", "Udīcyavṛtti", true},
		{"GGGGGGGGGGLGLGGGG", "Āryāgīti", true},
		{"GGGGGGGGGGLGLGGLLG", "Āryāgīti", false},
	} {
		if got := ofWeights(c.weights).Name; (got == c.name) != c.is {
			t.Errorf("%s: %s", c.weights, got)
		}
	}
}
