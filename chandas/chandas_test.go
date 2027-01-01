package chandas

import "testing"

func TestBhagavadGitaAnustubhExact(t *testing.T) {
	// Bhagavad Gītā 1.1 full 32-syllable Śloka
	bg11 := "धर्मक्षेत्रे कुरुक्षेत्रे समवेता युयुत्सवः । मामकाः पाण्डवाश्चैव किमकुर्वत सञ्जय ॥"
	m := AnalyzeMeter(bg11)
	if m.Syllables != 32 {
		t.Errorf("want m.Syllables == 32, got %+v", m)
	}
	if !m.Exact {
		t.Errorf("want m.Exact, got %+v", m)
	}
	if m.Name != "Anuṣṭubh / Śloka" {
		t.Errorf("want m.Name == 'Anuṣṭubh / Śloka', got %+v", m)
	}

	// First hemistich alone (16 syllables, pathyā cadence)
	h := AnalyzeMeter("धर्मक्षेत्रे कुरुक्षेत्रे समवेता युयुत्सवः")
	if h.Syllables != 16 {
		t.Errorf("want h.Syllables == 16, got %+v", h)
	}
	if !h.Exact {
		t.Errorf("want h.Exact, got %+v", h)
	}

	// Simulated OCR dropped syllable -> 15 syllables -> meter broken!
	bad := AnalyzeMeter("धर्मक्षेत्रे कुरुक्षेत्रे समवेता युयुत्सः")
	if bad.Syllables != 15 {
		t.Errorf("want bad.Syllables == 15, got %+v", bad)
	}
	if bad.Exact {
		t.Errorf("want !bad.Exact, got %+v", bad)
	}
}

func TestRigvedaGayatriExact(t *testing.T) {
	// Ṛgveda 1.1.1 (exact 24-syllable Gāyatrī with full Vedic accents!)
	rv111 := "अ॒ग्निमी॑ळे पु॒रोहि॑तं य॒ज्ञस्य॑ दे॒वमृ॒त्विज॑म् । होता॑रं रत्न॒धात॑मम् ॥"
	m := AnalyzeMeter(rv111)
	if m.Syllables != 24 {
		t.Errorf("want m.Syllables == 24, got %+v", m)
	}
	if !m.Exact {
		t.Errorf("want m.Exact, got %+v", m)
	}
	if m.Name != "Gāyatrī (3×8)" {
		t.Errorf("want m.Name == 'Gāyatrī (3×8)', got %+v", m)
	}
}

func TestClassicalIndravajraAndVasantatilaka(t *testing.T) {
	// Indravajrā 11-syllable pāda: G G L G G L L G L G G
	m := AnalyzeMeter("अर्थो हि कन्या परकीय एव")
	if m.Syllables != 11 {
		t.Errorf("want m.Syllables == 11, got %+v", m)
	}
	if !m.Exact {
		t.Errorf("want m.Exact, got %+v", m)
	}
	if m.Name != "Indravajrā" {
		t.Errorf("want m.Name == 'Indravajrā', got %+v", m)
	}

	// Śrīmad Bhāgavatam 1.1.2: full 4-pāda 76-syllable Śārdūlavikrīḍita
	sb112 := "धर्मः प्रोज्झितकैतवोऽत्र परमो निर्मत्सराणां सतां वेद्यं वास्तवमत्र वस्तु शिवदं तापत्रयोन्मूलनम् । श्रीमद्भागवते महामुनिकृते किं वा परैरीश्वरः सद्यो हृद्यवरुध्यतेऽत्र कृतिभिः शुश्रूषुभिस्तत्क्षणात् ॥"
	s := AnalyzeMeter(sb112)
	if s.Syllables != 76 {
		t.Errorf("want s.Syllables == 76, got %+v", s)
	}
	if !s.Exact {
		t.Errorf("want s.Exact, got %+v", s)
	}
	if s.Name != "Śārdūlavikrīḍita" {
		t.Errorf("want s.Name == 'Śārdūlavikrīḍita', got %+v", s)
	}

	// Śrīmad Bhāgavatam 1.2.23: full 4-pāda 56-syllable Vasantatilakā
	sb1223 := "सत्त्वं रजस्तम इति प्रकृतेर्गुणास्तैर्युक्तः परः पुरुष एक इहास्य धत्ते । स्थित्यादये हरिविरिञ्चिहरेति संज्ञाः श्रेयांसि तत्र खलु सत्त्वतनोर्नृणां स्युः ॥"
	v := AnalyzeMeter(sb1223)
	if v.Syllables != 56 {
		t.Errorf("want v.Syllables == 56, got %+v", v)
	}
	if !v.Exact {
		t.Errorf("want v.Exact, got %+v", v)
	}
	if v.Name != "Vasantatilakā" {
		t.Errorf("want v.Name == 'Vasantatilakā', got %+v", v)
	}

	// Kālidāsa Meghadūta 1.1: Mandākrāntā (tests 6.1.73 prosodic weight of single छ in स्निग्धछायातरुषु!)
	megh11 := "कश्चित्कान्ताविरहगुरुणा स्वाधिकारात्प्रमत्तः शापेनास्तंगमितमहिमा वर्षभोग्येण भर्तुः । यक्षश्चक्रे जनकतनयास्नानपुण्योदकेषु स्निग्धछायातरुषु वसतिं रामगिर्याश्रमेषु ॥"
	mg := AnalyzeMeter(megh11)
	if mg.Syllables != 68 {
		t.Errorf("want mg.Syllables == 68, got %+v", mg)
	}
	if !mg.Exact {
		t.Errorf("want mg.Exact, got %+v", mg)
	}
	if mg.Name != "Mandākrāntā" {
		t.Errorf("want mg.Name == 'Mandākrāntā', got %+v", mg)
	}

	// Amaruśataka 4: 68-syllable Hariṇī
	amaru4 := "अलसवलितैः प्रेमार्द्रार्द्रैर्मुहुर्मुकुलीकृतैः क्षणमभिमुखैर्लज्जालोलैर्निमेषपराङ्मुखैः । हृदयनिहितं भावाकूतं वमद्भिरिवेक्षणैः कथय सुकृती कोऽयं मुग्धे त्वयाद्य विलोक्यते ॥"
	har := AnalyzeMeter(amaru4)
	if har.Syllables != 68 {
		t.Errorf("want har.Syllables == 68, got %+v", har)
	}
	if !har.Exact {
		t.Errorf("want har.Exact, got %+v", har)
	}
	if har.Name != "Hariṇī" {
		t.Errorf("want har.Name == 'Hariṇī', got %+v", har)
	}
}

func TestSpeakerLabelsAndInexactMeters(t *testing.T) {
	// A narrator label (`अर्जुन उवाच ।`) is not part of the verse (Gītā 18.1).
	g := AnalyzeMeter("अर्जुन उवाच । संन्यासस्य महाबाहो तत्त्वमिच्छामि वेदितुम् । त्यागस्य च हृषीकेश पृथक्केशिनिषूदन ॥ 18.1 ॥")
	if g.Syllables != 32 {
		t.Errorf("want g.Syllables == 32, got %+v", g)
	}
	if g.Name != "Anuṣṭubh / Śloka" {
		t.Errorf("want g.Name == 'Anuṣṭubh / Śloka', got %+v", g)
	}

	// Ṛgveda 9.61.30: catalectic Gāyatrī (16 + 7) identified from its pāda structure, inexact.
	rv := AnalyzeMeter("या ते॑ भी॒मान्यायु॑धा ति॒ग्मानि॒ संति॒ धूर्व॑णे । रक्षा॑ समस्य नो नि॒दः ॥ 9.61.30 ॥")
	if rv.Name != "Gāyatrī (3×8)" {
		t.Errorf("want rv.Name == 'Gāyatrī (3×8)', got %+v", rv)
	}
	if rv.Exact {
		t.Errorf("want !rv.Exact, got %+v", rv)
	}

	// Three-hemistich (6-pāda) epic śloka is not a Jagatī.
	six := AnalyzeMeter("धर्मक्षेत्रे कुरुक्षेत्रे समवेता युयुत्सवः । मामकाः पाण्डवाश्चैव किमकुर्वत सञ्जय । धर्मक्षेत्रे कुरुक्षेत्रे समवेता युयुत्सवः ॥")
	if six.Name != "Anuṣṭubh / Śloka (6 pādas)" {
		t.Errorf("want six.Name == 'Anuṣṭubh / Śloka (6 pādas)', got %+v", six)
	}

	// Saundarya Laharī 58 with one scribal weight error still reads as Śikhariṇī (inexact).
	sl := AnalyzeMeter("अरालं ते पाणियुगलमगराजन्यतनये न केषामाधत्ते कुसुमशरकोदण्डकुतुकम् । तिरश्चीनो यत्र श्रवणपथमुल्लंघ्य विलसन् अपाङ्गव्यासङ्गो दिशति शरसन्धानधिषणाम् ॥")
	if sl.Name != "Śikhariṇī" {
		t.Errorf("want sl.Name == 'Śikhariṇī', got %+v", sl)
	}
	if sl.Exact {
		t.Errorf("want !sl.Exact, got %+v", sl)
	}

	// Unpunctuated prose is never forced into a meter.
	prose := AnalyzeMeter("स कदा चिन् मृगयां यातः पारिक्षितो जनमेजयः कस्मिंश् चित् स्वविषयोद्देशे आश्रमम् अपश्यत्")
	if prose.Name != "Unknown" {
		t.Errorf("want prose.Name == 'Unknown', got %+v", prose)
	}
}
