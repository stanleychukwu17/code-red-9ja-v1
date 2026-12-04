# Geopolitical Image Prompt Catalog (`election-demo/`)

A complete catalog of **72 standalone, zone-tailored smartphone image prompts** mapped 1-to-1 to the exact `election-demo/{1..12}/{zone}-images/` directories expected by [asset_resolver.go](../apps/api/internal/service/simulation/asset_resolver.go).

---

## Global Smartphone Realism Tokens

Append or keep these built-in optical cues (already baked into every prompt below) so outputs look like genuine WhatsApp / Free9ja field uploads rather than glossy DSLR or studio renders:
- **Camera**: Candid handheld smartphone photo (Tecno Camon / Infinix Note / Samsung Galaxy A-series), vertical `9:16` aspect ratio (`--ar 9:16 --style raw` on Midjourney, or `768x1344` / `9:16` on Flux.1 / Imagen / Ideogram).
- **Optics & Lighting**: Slight lens glare from West African sunlight, natural skin sheen, slight motion blur on walking bystanders, mild JPEG compression grain, eye-level or slightly tilted chest-height framing.
- **Anti-Gloss Rule**: Never use words like *cinematic, 8k, studio lighting, shallow depth of field, DSLR, bokeh*.

> [!WARNING]
> **Critical Rule for `8-results-declared` & EC8A Forms**
> Do **NOT** prompt for legible, close-up Form EC8A sheets. AI-generated text looks distorted to executives and triggers `result_is_ai_generated` / `ai_generated_image` flags in Gemini. All `8-results-declared` prompts below depict **presiding officers announcing results aloud, celebratory crowds, and agents holding folded sheets or taking distant wall photos** — leaving actual close-up EC8A sheets to your real scraped 2023 INEC pool.

---

## 6 Geopolitical Zone Visual DNA Profiles

| Zone Slug | Representative States | Soil, Terrain & Architecture | Wardrobe & Crowd Culture | Lighting & Atmosphere |
| :--- | :--- | :--- | :--- | :--- |
| **`north-west`** | Kano, Kaduna, Katsina, Jigawa, Kebbi, Sokoto, Zamfara | Sun-baked ochre/sand-colored concrete walls, flat-roofed government school blocks, dusty pale earth, neem and acacia trees, corrugated zinc perimeter gates | Men in babbar riga / kaftans and Hausa zanna bukar / Kufi caps; **separate gender queues** with women in colorful hijabs, abayas, and patterned Ankara wrappers | Bright, dry Sahelian sunlight, fine dust haze, crisp harsh midday shadows |
| **`north-east`** | Borno, Adamawa, Bauchi, Gombe, Taraba, Yobe | Arid sandy courtyards, older chalky-white/ochre primary school verandas, sparse thorny shade trees, metal kiosk stalls in background | Men in long tunics, kaftans, embroidered caps; women queued separately in modest hijabs, veils, and bright printed fabrics | Intense bright sun, golden-yellow dusty glare, wide open dry compounds |
| **`north-central`** | FCT Abuja, Benue, Kogi, Kwara, Nasarawa, Niger, Plateau | Mixed Guinea savannah red-brown laterite dirt, low concrete school bungalows, mango and cashew trees, rocky hills or semi-urban Abuja asphalt edge | Diverse mix: Ankara, casual polo shirts, jeans, modest headscarves, baseball caps, kaftans and traditional Tiv/Igala/Nupe fabrics | Warm bright daylight, occasional mid-afternoon haze or scattered cumulus clouds |
| **`south-west`** | Lagos, Oyo, Ogun, Ondo, Osun, Ekiti | Dense urban/semi-urban Yoruba neighborhoods, yellow-and-black Lagos danfo buses or keke napep glimpses in street distance, weathered plastered walls with fading posters, concrete courtyards | Casual Lagos/Ibadan streetwear, polo shirts, t-shirts, Ankara boubous, gele/headties, agbada on elders, sunglasses, power banks in hand | Humid tropical daylight, warm glare off concrete, busy neighborhood density |
| **`south-east`** | Enugu, Anambra, Imo, Abia, Ebonyi | Lush red clay/laterite earth, vibrant green palm and breadfruit trees, community civic halls and painted school blocks with metal burglar-proof bars | Casual shirts, polo tees, Isiagu-inspired prints, women in crisp Ankara skirt-and-blouse sets and headscarves, elders with walking sticks or red caps | Bright humid afternoon sun with dappled palm-leaf shadows and rich red soil |
| **`south-south`** | Rivers, Delta, Bayelsa, Akwa Ibom, Cross River, Edo | High-humidity coastal/delta terrain, damp moss-streaked concrete walls, zinc-roofed community town halls, palm trees, muddy puddles on unpaved roads | Relaxed coastal casual wear, lightweight t-shirts, floral shirts, Ankara wrappers, baseball caps, plastic rain umbrellas ready for sudden showers | Humid overcast or bright tropical glare, wet soil sheen, heavy cloud build-up in afternoon |

---

## Variation Multipliers (Scale 1 Prompt -> 20+ Unique Images)

To fill each folder with 15–30 distinct images without losing authenticity, swap any of these modifiers into the prompt:
1. **Angle**: `eye-level chest height` → `slightly tilted over-the-shoulder POV` → `low bench-level perspective` → `veranda step looking down`.
2. **Weather / Sky**: `harsh bright sun` → `bright hazy overcast sky` → `dappled tree shade` → `humid light drizzle`.
3. **Crowd Density**: `small cluster of 15 early voters` → `dense line of 80+ voters` → `packed lively courtyard`.
4. **Foreground Props**: `plastic cooler and umbrella` → `wooden classroom bench` → `handheld water sachet and PVC voter card`.

---

## Folder 1: `election-demo/1-just-arrived/` (Polling Agent Arrival)

### `election-demo/1-just-arrived/north-west-images/`
```text
Candid vertical 9:16 handheld smartphone photo taken at 7:20 AM on a budget Infinix phone from an agent's perspective arriving at a dusty sand-colored public primary school gate in Kano State, North-West Nigeria. Pale ochre earth courtyard under neem trees, a small cluster of early Nigerian male voters in kaftans and Kufi caps standing near the open iron gate, and a few women in colorful hijabs waiting calmly along the shaded veranda wall. Empty polling courtyard before INEC setup, soft early morning Sahelian sun casting long shadows, slight handheld tilt and realistic mobile sensor grain --ar 9:16 --style raw
```

### `election-demo/1-just-arrived/north-east-images/`
```text
Candid vertical 9:16 smartphone camera photo taken at 7:15 AM from a polling agent arriving at an open-space community primary school yard in Bauchi State, North-East Nigeria. Chalky weathered concrete school block with corrugated zinc roof, dry sandy ground with sparse thorn trees, a small group of early voters in long embroidered tunics and women in modest veils waiting patiently near a low concrete wall. Crisp early morning desert-edge sunlight, unedited raw mobile phone look with slight motion blur --ar 9:16 --style raw
```

### `election-demo/1-just-arrived/north-central-images/`
```text
Candid vertical 9:16 handheld smartphone photo taken at 7:25 AM on a Tecno phone arriving at a semi-urban government secondary school polling unit in Minna, Niger State, North-Central Nigeria. Red-brown laterite gravel driveway, low concrete classrooms under large mango trees, ten early voters in casual polo shirts, Ankara tops, and headscarves chatting peacefully near the entrance board. Warm early morning golden sunlight filtering through leaves, authentic raw mobile photography --ar 9:16 --style raw
```

### `election-demo/1-just-arrived/south-west-images/`
```text
Candid vertical 9:16 smartphone photo taken at 7:15 AM from an agent arriving at a busy street-side primary school polling unit in Surulere, Lagos, South-West Nigeria. Concrete courtyard with weathered painted walls, metal school gate open, glimpse of a yellow commercial bus passing on the street outside, a few early Yoruba voters in t-shirts, Ankara boubous, and headscarves sitting on low concrete ledges holding voter cards. Warm humid early morning light, candid unpolished mobile shot --ar 9:16 --style raw
```

### `election-demo/1-just-arrived/south-east-images/`
```text
Candid vertical 9:16 smartphone photo taken at 7:20 AM on a budget Android phone arriving at a lush green community civic hall polling unit in Awka, Anambra State, South-East Nigeria. Rich red laterite soil, tall palm trees bordering the compound, weathered cream-painted building with iron security bars, a handful of early Igbo voters in casual shirts and Ankara wrappers standing calmly near the steps. Soft morning tropical sunlight with dappled palm shadows, authentic phone grain --ar 9:16 --style raw
```

### `election-demo/1-just-arrived/south-south-images/`
```text
Candid vertical 9:16 handheld smartphone photo taken at 7:25 AM arriving at a humid town hall polling unit in Yenagoa, Bayelsa State, South-South Nigeria. Damp moss-streaked concrete courtyard with a few shallow puddles from overnight rain, tall oil palms, rusted zinc-roofed veranda, a small group of early Niger Delta voters in light t-shirts, baseball caps, and colorful wrappers waiting with folded umbrellas. Soft hazy overcast morning light, authentic unedited mobile camera look --ar 9:16 --style raw
```

---

## Folder 2: `election-demo/2-not-started/` (INEC Setup & Pre-Poll Wait)

### `election-demo/2-not-started/north-west-images/`
```text
Candid vertical 9:16 smartphone photo taken at 8:05 AM at a primary school polling unit in Katsina State, North-West Nigeria. Two young NYSC ad-hoc corps members in green INEC reflective vests unpacking blue translucent ballot boxes and folding cardboard voting cubicles beside a plastic table under a neem tree. Separate early queues of men in babbar riga and women in hijabs looking on from across the dusty courtyard. Bright morning sun, unpolished raw mobile shot --ar 9:16 --style raw
```

### `election-demo/2-not-started/north-east-images/`
```text
Candid vertical 9:16 mobile phone photo taken at 8:10 AM at an open field polling unit in Maiduguri, Borno State, North-East Nigeria. An empty plastic folding table under a green INEC canopy waiting for materials while an unarmed uniformed NSCDC officer stands beside two wooden benches. About thirty early voters in kaftans and hijabs sitting calmly in the shade of a concrete classroom wall. Harsh bright morning light, authentic smartphone grain --ar 9:16 --style raw
```

### `election-demo/2-not-started/north-central-images/`
```text
Candid vertical 9:16 smartphone photo taken at 8:15 AM at a school veranda polling unit in Makurdi, Benue State, North-Central Nigeria. INEC presiding officer in green reflective vest pasting the printed voter register paper list onto a weathered concrete pillar while two ad-hoc staff arrange plastic chairs and a cardboard voting booth on red earth. Voters waiting neatly behind a taped boundary line. Clear morning sunlight, raw handheld phone camera aesthetic --ar 9:16 --style raw
```

### `election-demo/2-not-started/south-west-images/`
```text
Candid vertical 9:16 smartphone photo taken at 8:00 AM in an urban courtyard polling unit in Ibadan, Oyo State, South-West Nigeria. NYSC corps members in green INEC vests setting up a green canopy tent and assembling cardboard polling booths on paved concrete while local Yoruba voters in casual shirts, caps, and Ankara outfits gather around checking their names on a wall-mounted voter list. Warm humid morning sunlight, slight motion blur, candid mobile capture --ar 9:16 --style raw
```

### `election-demo/2-not-started/south-east-images/`
```text
Candid vertical 9:16 mobile phone photo taken at 8:15 AM at a village square school compound in Owerri, Imo State, South-East Nigeria. Two INEC ad-hoc staff in green vests carrying sealed black ballot box trunks from a white minibus across red laterite earth toward a shaded veranda table, watched eagerly by a growing morning crowd in polo tees and patterned wrappers. Bright tropical sun filtering through palm fronds, authentic raw phone photo --ar 9:16 --style raw
```

### `election-demo/2-not-started/south-south-images/`
```text
Candid vertical 9:16 smartphone photo taken at 8:10 AM at a community primary school polling unit in Warri, Delta State, South-South Nigeria. INEC presiding officer in green vest setting up a plastic table and transparent ballot boxes beneath a zinc-roofed veranda to stay clear of damp ground, while voters wearing casual t-shirts and carrying umbrellas line up patiently along the veranda edge. Humid bright overcast daylight, realistic mobile camera texture --ar 9:16 --style raw
```

---

## Folder 3: `election-demo/3-active/` (Active Accreditation & Peaceful Voting)

### `election-demo/3-active/north-west-images/`
```text
Candid vertical 9:16 handheld smartphone photo at 10:45 AM showing active peaceful voting at a school courtyard polling unit in Zaria, Kaduna State, North-West Nigeria. Long orderly dual queues: men in kaftans and caps on the left and women in vibrant hijabs and abayas on the right, standing under bright Sahelian sun. At the center plastic table under an INEC canopy, an NYSC corps member holds up a handheld BVAS tablet for facial accreditation. Raw documentary phone photo, dusty air, harsh midday shadows --ar 9:16 --style raw
```

### `election-demo/3-active/north-east-images/`
```text
Candid vertical 9:16 smartphone photo taken at 11:15 AM during active voting in Gombe State, North-East Nigeria. A Nigerian voter in a striped kaftan and Kufi cap dropping a folded paper ballot into a sealed translucent plastic ballot box with a green lid, supervised by two NYSC staff in green INEC vests and seated party agents watching closely. Long peaceful queue of men and women in hijabs visible in the sunny sandy background. Raw mobile camera look --ar 9:16 --style raw
```

### `election-demo/3-active/north-central-images/`
```text
Candid vertical 9:16 smartphone photo at 11:30 AM at a lively polling unit in Garki, FCT Abuja, North-Central Nigeria. Diverse Nigerian voters in casual shirts, dresses, sunglasses, and headscarves queuing calmly across a red-earth and concrete school compound. Near the cardboard voting cubicle, an elderly woman is assisted to the front for priority voting by a smiling NYSC official in a green INEC vest. Bright overhead sun, authentic handheld smartphone framing --ar 9:16 --style raw
```

### `election-demo/3-active/south-west-images/`
```text
Candid vertical 9:16 handheld phone photo taken at 10:30 AM in Ikeja, Lagos State, South-West Nigeria. Packed yet orderly neighborhood polling unit along a concrete school yard lined with parked motorcycles and trees. Voters in everyday Lagos streetwear, t-shirts, caps, and Ankara outfits hold PVC cards and umbrellas while one voter stands behind a cardboard INEC voting cubicle marking a ballot. Warm humid sun glare, authentic Infinix smartphone look --ar 9:16 --style raw
```

### `election-demo/3-active/south-east-images/`
```text
Candid vertical 9:16 smartphone photo taken at 11:00 AM at a school polling unit in Nsukka, Enugu State, South-East Nigeria. Long calm queue winding across red clay earth beneath palm and mango trees. At the wooden table under an INEC banner, a young voter has his thumb checked by a female NYSC official holding a BVAS device while a police officer stands quietly beside the translucent ballot box. Bright tropical daylight, candid raw mobile shot --ar 9:16 --style raw
```

### `election-demo/3-active/south-south-images/`
```text
Candid vertical 9:16 smartphone photo taken at 11:45 AM in Port Harcourt, Rivers State, South-South Nigeria. High-turnout polling unit inside a fenced community school compound, crowd of Niger Delta voters in colorful t-shirts, baseball caps, and Ankara wrappers standing in an orderly queue with open sun umbrellas. Under a green INEC canopy, an official checks a PVC card with a BVAS tablet while party agents sit on plastic chairs nearby. Humid midday glare, authentic raw phone photo --ar 9:16 --style raw
```

---

## Folder 4: `election-demo/4-suspended/` (Temporary Pause — BVAS, Rain, Materials, Crowd)

### `election-demo/4-suspended/north-west-images/`
```text
Candid vertical 9:16 close-up over-the-shoulder smartphone photo taken at 12:20 PM at a dusty polling unit in Sokoto State, North-West Nigeria. A male NYSC presiding officer in a green INEC vest holds a dead or frozen handheld BVAS tablet plugged into a small black power bank while frustrated male voters in kaftans and Kufi caps lean over the plastic table waiting for accreditation to resume. Harsh bright midday glare, authentic unedited phone camera shot --ar 9:16 --style raw
```

### `election-demo/4-suspended/north-east-images/`
```text
Candid vertical 9:16 smartphone photo taken at 1:00 PM in Yola, Adamawa State, North-East Nigeria showing voting temporarily paused due to a ballot paper shortage. Empty cardboard voting cubicle and sealed ballot box on a plastic table while an INEC staff member speaks urgently into a mobile phone, surrounded by restless waiting voters in tunics and hijabs sitting under a neem tree. Harsh dry afternoon sunlight, raw mobile framing --ar 9:16 --style raw
```

### `election-demo/4-suspended/north-central-images/`
```text
Candid vertical 9:16 handheld phone photo taken at 12:45 PM in Lokoja, Kogi State, North-Central Nigeria. Crowd of impatient voters gathered tightly around an INEC plastic table waving their PVC cards as two NYSC staff and an unarmed police officer gesture calmly to restore queue order during a temporary crowd-control pause. Dusty red-earth courtyard, bright noon sun, slight motion blur --ar 9:16 --style raw
```

### `election-demo/4-suspended/south-west-images/`
```text
Candid vertical 9:16 smartphone photo taken at 1:15 PM at a polling unit in Abeokuta, Ogun State, South-West Nigeria. Voting paused due to BVAS accreditation slowdown: a small group of Yoruba voters in casual t-shirts and Ankara outfits crowding around an INEC desk where a corps member examines a BVAS screen under a shaded canopy, while a couple of people hold bottles of water in the humid heat. Authentic mobile camera grain --ar 9:16 --style raw
```

### `election-demo/4-suspended/south-east-images/`
```text
Candid vertical 9:16 handheld smartphone photo taken at 1:30 PM from beneath a corrugated zinc school veranda in Umuahia, Abia State, South-East Nigeria. Sudden heavy tropical afternoon rain pouring across the red laterite school field, forcing INEC officials in green vests to carry the blue-lidded ballot box and plastic table under the shelter while soaked voters huddle tightly against the classroom wall. Dark rain clouds, realistic low-light phone grain --ar 9:16 --style raw
```

### `election-demo/4-suspended/south-south-images/`
```text
Candid vertical 9:16 smartphone photo taken at 1:40 PM at a coastal polling unit in Calabar, Cross River State, South-South Nigeria. Heavy tropical downpour flooding the muddy courtyard outside a community hall veranda; voters stand squeezed under the eaves holding open umbrellas while INEC ad-hoc staff protect cardboard cubicles and ballot boxes wrapped in clear polythene sheets. Overcast gray-blue rainy light, candid unpolished mobile photo --ar 9:16 --style raw
```

---

## Folder 5: `election-demo/5-disrupted/` (Critical Disruption Aftermath — Policy-Safe Documentary Style)

*(Prompts depict chaotic aftermath, overturned furniture, scattered paper, fleeing crowds, and security intervention without graphic injury or close-up weapons so image generators approve every generation.)*

### `election-demo/5-disrupted/north-west-images/`
```text
Shaky candid vertical 9:16 smartphone photo taken urgently from 20 meters away at a disrupted outdoor polling unit in Kano State, North-West Nigeria. Overturned white plastic chairs and a collapsed cardboard voting booth lying in pale kicked-up dust, people in kaftans and hijabs hurrying away toward a concrete school building gate, an empty INEC table tipped sideways. Harsh bright afternoon sun, strong motion blur and mobile compression --ar 9:16 --style raw
```

### `election-demo/5-disrupted/north-east-images/`
```text
Urgent vertical 9:16 handheld mobile photo from a distance at an open-space polling unit in Jalingo, Taraba State, North-East Nigeria. A green INEC canopy tilted sideways over scattered blank papers in the dry dirt, voters dispersing rapidly down a dusty lane while two unarmed security officers wave people back from the area. Unsteady camera tilt, realistic smartphone blur --ar 9:16 --style raw
```

### `election-demo/5-disrupted/north-central-images/`
```text
Candid vertical 9:16 urgent smartphone photo taken from behind a concrete pillar at a polling unit in Lafia, Nasarawa State, North-Central Nigeria. Chaotic aftermath of a crowd disruption: broken plastic chairs on red earth, scattered water sachets and flyers, INEC ad-hoc staff in green vests hurriedly packing a BVAS case as people scatter across the courtyard. Harsh afternoon light, shaky mobile framing --ar 9:16 --style raw
```

### `election-demo/5-disrupted/south-west-images/`
```text
Shaky vertical 9:16 mobile phone photo captured mid-motion at a crowded urban street polling unit in Mushin, Lagos, South-West Nigeria. People in t-shirts and caps running past parked motorcycles as a wooden INEC table lies overturned on concrete pavement, papers blowing across the ground near a concrete fence wall. Warm afternoon glare, heavy motion blur and authentic WhatsApp video-still quality --ar 9:16 --style raw
```

### `election-demo/5-disrupted/south-east-images/`
```text
Candid vertical 9:16 urgent smartphone photo taken from a classroom veranda in Abakaliki, Ebonyi State, South-East Nigeria. Empty overturned plastic chairs and scattered debris on red laterite dirt in front of palm trees after a crowd dispersal, two NYSC corps members in green vests hurrying inside a classroom doorway carrying a blue storage trunk. Overcast afternoon light, raw tilted mobile angle --ar 9:16 --style raw
```

### `election-demo/5-disrupted/south-south-images/`
```text
Shaky vertical 9:16 smartphone photo captured urgently at a riverside town polling unit in Yenagoa, Bayelsa State, South-South Nigeria. Crowd scattering quickly down a damp concrete street past zinc-roofed shops, overturned plastic canopy poles and spilled chairs on wet ground, security personnel in dark uniforms rushing forward into the frame. Humid afternoon light, realistic motion blur --ar 9:16 --style raw
```

---

## Folder 6: `election-demo/6-concluded/` (Close of Polls — Cutoff Queue & Cancelling Unused Ballots)

### `election-demo/6-concluded/north-west-images/`
```text
Candid vertical 9:16 smartphone photo taken at 2:45 PM at a primary school polling unit in Birnin Kebbi, Kebbi State, North-West Nigeria. A uniformed security officer stands behind the very last male voter in a kaftan marking the official queue cutoff at close of polls while INEC staff sit at the shaded plastic table preparing to stamp unused ballot booklets. Warm afternoon Sahelian sun, realistic mobile camera framing --ar 9:16 --style raw
```

### `election-demo/6-concluded/north-east-images/`
```text
Candid vertical 9:16 handheld phone photo taken at 2:50 PM in Damaturu, Yobe State, North-East Nigeria. The last remaining voter in a blue kaftan drops a ballot into the sealed ballot box while a tired NYSC presiding officer in a green vest prepares to seal the top slot and cancel unused ballot papers at the wooden desk. Golden late-afternoon glare across dusty sand, raw phone photo --ar 9:16 --style raw
```

### `election-demo/6-concluded/north-central-images/`
```text
Candid vertical 9:16 smartphone photo taken at 2:40 PM at a school courtyard polling unit in Ilorin, Kwara State, North-Central Nigeria. INEC presiding officer standing at the plastic table holding up a thick bundle of unused ballot papers while stamping and cancelling them in front of three seated party agents wearing lanyard tags. Warm afternoon sun, authentic mobile grain --ar 9:16 --style raw
```

### `election-demo/6-concluded/south-west-images/`
```text
Candid vertical 9:16 smartphone photo taken at 2:55 PM in Akure, Ondo State, South-West Nigeria. Queue officially closed: only a few remaining voters stand inside a taped perimeter beside a police officer while INEC officials at the table neatly stack unused ballot booklets and tally voter register checklists. Warm afternoon light on concrete courtyard, candid phone photo --ar 9:16 --style raw
```

### `election-demo/6-concluded/south-east-images/`
```text
Candid vertical 9:16 mobile phone photo taken at 2:45 PM at a polling unit in Aba, Abia State, South-East Nigeria. The last elderly Igbo woman in an Ankara wrapper and headtie finishes casting her ballot into the translucent ballot box as an INEC official in a green vest closes the voting booth and bystanders watch calmly from under palm shade. Warm afternoon daylight, authentic smartphone photo --ar 9:16 --style raw
```

### `election-demo/6-concluded/south-south-images/`
```text
Candid vertical 9:16 smartphone photo taken at 2:50 PM at a community town hall polling unit in Uyo, Akwa Ibom State, South-South Nigeria. Voting concluded: NYSC staff in green vests sealing the slot of the ballot box with red plastic security seals at a table while party agents observe closely and remaining citizens sit patiently on plastic chairs waiting for sorting to begin. Humid late-afternoon light, raw phone camera aesthetic --ar 9:16 --style raw
```

---

## Folder 7: `election-demo/7-counting-sorting/` (Dusk & Torchlight Ballot Sorting & Counting)

### `election-demo/7-counting-sorting/north-west-images/`
```text
Candid vertical 9:16 smartphone photo taken at 4:45 PM in warm golden-hour dusk light at a school polling unit in Gusau, Zamfara State, North-West Nigeria. A large semi-circle of male voters in kaftans and Kufi caps standing around a plastic table as a young NYSC official in a green vest holds up an unfolded thumbprinted paper ballot high above the sorted paper stacks for everyone to verify. Long evening shadows, authentic handheld phone look --ar 9:16 --style raw
```

### `election-demo/7-counting-sorting/north-east-images/`
```text
Raw vertical 9:16 low-light smartphone photo taken at 5:30 PM at dusk in Dutse / Maiduguri open school courtyard, North-East Nigeria. Tight ring of citizens holding glowing smartphone flashlights aimed onto a wooden table covered in small separated stacks of paper ballots while an INEC presiding officer counts them aloud. Heavy evening mobile grain, harsh torch glare on faces, authentic documentary photo --ar 9:16 --style raw
```

### `election-demo/7-counting-sorting/north-central-images/`
```text
Candid vertical 9:16 mobile phone photo taken at 5:15 PM on a school veranda in Jos, Plateau State, North-Central Nigeria. INEC ad-hoc staff seated behind a table piled with sorted paper ballots separated into neat stacks weighted down with small stones against the evening breeze, while attentive party agents with clipboards lean forward watching every sheet. Warm fading twilight, natural smartphone noise --ar 9:16 --style raw
```

### `election-demo/7-counting-sorting/south-west-images/`
```text
Raw vertical 9:16 handheld phone photo taken at 5:40 PM at twilight in a crowded Lagos neighborhood polling unit, South-West Nigeria. Dozens of residents in t-shirts and Ankara outfits holding up phone flashlights and rechargeable LED lanterns around a wooden table where an INEC official displays a ballot paper aloft during public tallying. Deep evening shadows, lens flare from torchlights, realistic mobile compression --ar 9:16 --style raw
```

### `election-demo/7-counting-sorting/south-east-images/`
```text
Candid vertical 9:16 smartphone photo taken at 5:10 PM under palm trees at dusk in Enugu State, South-East Nigeria. Translucent ballot box emptied onto a long wooden bench; two NYSC staff in green vests sorting thumbprinted ballots into party piles while local observers in casual shirts stand behind a rope line pointing and counting along. Warm fading tropical twilight, authentic phone grain --ar 9:16 --style raw
```

### `election-demo/7-counting-sorting/south-south-images/`
```text
Raw vertical 9:16 low-light smartphone photo taken at 5:50 PM inside a dimly lit town hall veranda in Benin City, Edo State, South-South Nigeria. Overhead bare bulb and several phone torches illuminating a plastic table packed with sorted paper ballot stacks; an INEC presiding officer raises a ballot paper clearly while party agents watch intently. Warm yellow-white mixed light, slight motion blur --ar 9:16 --style raw
```

---

## Folder 8: `election-demo/8-results-declared/` (Announcement, Cheering Crowd & Signing — NO Legible Close-Up AI EC8A)

*(Reminder: Prompts focus on announcements, cheering crowds, and agents holding/signing folded copies or distant blurred wall-pasting context — never legible close-up AI-generated EC8A spreadsheets.)*

### `election-demo/8-results-declared/north-west-images/`
```text
Candid vertical 9:16 smartphone photo taken at 6:15 PM at dusk in Kano State, North-West Nigeria. An INEC presiding officer in a green reflective vest standing beside a plastic table holding a clipboard and calling out final tallies aloud to an attentive crowd of men in kaftans and Kufi caps who are clapping and raising phones to record. Warm twilight sky, slight motion blur, raw mobile photography --ar 9:16 --style raw
```

### `election-demo/8-results-declared/north-east-images/`
```text
Candid vertical 9:16 handheld phone photo taken at 6:05 PM in Bauchi State, North-East Nigeria. Three party agents in kaftans and lanyard badges leaning over a wooden veranda table signing duplicate paper result booklets with blue pens under a rechargeable LED lamp while an NYSC official stamps the carbon copies. Dusk lighting, natural phone grain, text on papers too small and angled to read --ar 9:16 --style raw
```

### `election-demo/8-results-declared/north-central-images/`
```text
Candid vertical 9:16 smartphone photo taken at 6:20 PM in Abuja, FCT, North-Central Nigeria. Joyful evening crowd of Nigerian voters clapping and smiling outside a school classroom wall where an INEC official in a green vest stands on a bench taping up a distant blurred paper result sheet out of readable focus. Flash illumination mixed with dusk twilight, authentic raw mobile shot --ar 9:16 --style raw
```

### `election-demo/8-results-declared/south-west-images/`
```text
Candid vertical 9:16 handheld phone photo taken at 6:30 PM under smartphone flashlights in Ibadan, Oyo State, South-West Nigeria. Celebratory group of Yoruba voters and party agents cheering with raised hands and smiling as a presiding officer shakes hands with agents after announcing the polling unit winner aloud. Dark evening street background, warm mobile flash glare, unedited phone look --ar 9:16 --style raw
```

### `election-demo/8-results-declared/south-east-images/`
```text
Candid vertical 9:16 smartphone photo taken at 6:10 PM on a community hall veranda in Owerri, Imo State, South-East Nigeria. Smiling party agents holding folded carbon-copy paper sheets and giving thumbs-up beside an INEC official packing up the sealed ballot box after result declaration, with citizens applauding in the dusky tropical background. Authentic mobile flash photography --ar 9:16 --style raw
```

### `election-demo/8-results-declared/south-south-images/`
```text
Candid vertical 9:16 low-light smartphone photo taken at 6:25 PM in Port Harcourt, Rivers State, South-South Nigeria. Elated crowd of Niger Delta youths and women in wrappers cheering and recording on smartphones as the NYSC presiding officer reads final vote figures aloud over a plastic table lit by two LED rechargeable lanterns. Authentic night smartphone noise and motion blur --ar 9:16 --style raw
```

---

## Folder 9: `election-demo/9-supervisor-collation-centre/` (Ward / LGA / State Collation Halls at Night)

### `election-demo/9-supervisor-collation-centre/north-west-images/`
```text
Candid vertical 9:16 handheld smartphone photo taken at 10:40 PM inside a bright fluorescent-lit local government town hall in Kaduna State, North-West Nigeria used as an INEC collation centre. Long rows of folding tables stacked with sealed brown INEC result envelopes and pink/white paper sheets; collation officers seated at the stage table while party supervisors in kaftans and Kufi caps watch attentively from plastic chairs. Slight indoor fluorescent glare, raw mobile look --ar 9:16 --style raw
```

### `election-demo/9-supervisor-collation-centre/north-east-images/`
```text
Candid vertical 9:16 mobile phone photo taken at 11:15 PM inside a spacious civic hall in Gombe State, North-East Nigeria functioning as a Ward/LGA collation centre. Tired collation officers in suits and kaftans sorting stacks of brown INEC envelopes under harsh overhead tube lights while armed police officers stand quietly by the entrance doors and supervisors check tally pads. Authentic smartphone grain --ar 9:16 --style raw
```

### `election-demo/9-supervisor-collation-centre/north-central-images/`
```text
Candid vertical 9:16 smartphone photo taken at 11:00 PM inside an LGA secretariat hall in Lokoja, Kogi State, North-Central Nigeria. A Nigerian collation officer speaking into a handheld microphone at a front table flanked by INEC officials in green vests, while party supervisors in the front row hold up clipboards and laptops verifying announced ward totals. Realistic indoor fluorescent lighting, unpolished mobile framing --ar 9:16 --style raw
```

### `election-demo/9-supervisor-collation-centre/south-west-images/`
```text
Candid vertical 9:16 handheld phone photo taken at 11:30 PM inside a crowded council hall in Ikeja, Lagos, South-West Nigeria. Rows of party supervisors wearing lanyards, casual shirts, and Ankara outfits seated on white plastic chairs facing a long INEC collation desk piled with brown tamper-evident result bags and calculators. Harsh overhead fluorescent tubes, realistic mobile lens flare --ar 9:16 --style raw
```

### `election-demo/9-supervisor-collation-centre/south-east-images/`
```text
Candid vertical 9:16 smartphone photo taken at 10:50 PM inside a local government collation hall in Awka, Anambra State, South-East Nigeria. Collation staff checking incoming ward result folders beneath bright white fluorescent lighting while party supervisors stand in clusters comparing tally sheets and checking phones, with uniformed security personnel standing near the wall. Raw candid smartphone shot --ar 9:16 --style raw
```

### `election-demo/9-supervisor-collation-centre/south-south-images/`
```text
Candid vertical 9:16 mobile phone photo taken at 11:45 PM inside a humid community auditorium in Warri, Delta State, South-South Nigeria used as an INEC collation centre. Standing ceiling fans blowing around a long table covered in brown INEC envelopes and result binders; tired party supervisors watching intently from plastic seats while security officers monitor the center aisle. Fluorescent indoor glare, authentic mobile grain --ar 9:16 --style raw
```

---

## Folder 10: `election-demo/10-supervisor-field-monitoring/` (Supervisor Inspection Across Units)

### `election-demo/10-supervisor-field-monitoring/north-west-images/`
```text
Candid vertical 9:16 smartphone photo taken at 11:00 AM from a party supervisor visiting an active polling unit in Katsina State, North-West Nigeria. A party supervisor wearing an accreditation lanyard tag speaking calmly with a seated polling agent near the edge of a dusty school courtyard while orderly separate queues of men in kaftans and women in hijabs continue voting in the background. Bright Sahelian sun, authentic raw phone photo --ar 9:16 --style raw
```

### `election-demo/10-supervisor-field-monitoring/north-east-images/`
```text
Candid vertical 9:16 mobile phone photo taken at 11:40 AM from a ward supervisor inspecting a rural polling unit in Yobe State, North-East Nigeria. A dusty white sedan parked near the outer school fence; in the foreground a polling agent in a cap points out a smooth voter queue under an INEC canopy while two observers hold clipboards. Bright dry midday light, candid unedited smartphone look --ar 9:16 --style raw
```

### `election-demo/10-supervisor-field-monitoring/north-central-images/`
```text
Candid vertical 9:16 smartphone photo taken at 12:10 PM by a field supervisor visiting a school polling unit in Makurdi, Benue State, North-Central Nigeria. Supervisor's POV showing two polling agents in party lanyards standing beside a shaded mango tree holding tally checklists while active voting proceeds smoothly at the INEC table 15 meters ahead. Warm midday sun, authentic mobile framing --ar 9:16 --style raw
```

### `election-demo/10-supervisor-field-monitoring/south-west-images/`
```text
Candid vertical 9:16 smartphone photo taken at 10:50 AM from an LGA supervisor conducting routine field inspection in Ibadan, Oyo State, South-West Nigeria. Busy neighborhood polling unit along a concrete street; a local polling agent in a polo shirt and lanyard confers briefly with the supervisor beside a parked motorcycle while voters queue orderly behind them. Humid bright daylight, candid phone grain --ar 9:16 --style raw
```

### `election-demo/10-supervisor-field-monitoring/south-east-images/`
```text
Candid vertical 9:16 mobile phone photo taken at 11:25 AM from a ward supervisor inspecting polling units in Aba, Abia State, South-East Nigeria. Rich red laterite compound under palm trees; two accredited agents holding water bottles and tally notebooks review morning turnout numbers together near the entrance steps while voting flows smoothly under the canopy behind them. Bright tropical sun, unpolished raw smartphone photo --ar 9:16 --style raw
```

### `election-demo/10-supervisor-field-monitoring/south-south-images/`
```text
Candid vertical 9:16 handheld phone photo taken at 12:00 PM from a field supervisor visiting a riverside community polling unit in Yenagoa, Bayelsa State, South-South Nigeria. Damp paved courtyard with palm trees; supervisor talking with a polling agent holding an umbrella and laminated ID card while voters line up calmly along the town hall veranda. Humid bright overcast light, candid mobile shot --ar 9:16 --style raw
```

---

## Folder 11: `election-demo/11-supervisor-logistics/` (RAC Material Dispatch & BVAS Support)

### `election-demo/11-supervisor-logistics/north-west-images/`
```text
Candid vertical 9:16 smartphone photo taken at 7:30 AM at an INEC Registration Area Centre (RAC) school compound in Sokoto State, North-West Nigeria. White commercial minibuses and pickup trucks lined up on pale sandy dirt being loaded with stacks of blue plastic ballot boxes and black BVAS protective cases by NYSC corps members in green vests while supervisors in kaftans monitor from the shade. Crisp morning Sahelian sun, authentic raw phone photo --ar 9:16 --style raw
```

### `election-demo/11-supervisor-logistics/north-east-images/`
```text
Candid vertical 9:16 smartphone photo taken at 7:50 AM outside a RAC distribution center in Maiduguri, Borno State, North-East Nigeria. Rows of stacked cardboard voting cubicles and sealed nylon material sacks laid out on a concrete veranda as an INEC official checks off ward allocation lists on a clipboard, watched by party supervisors and drivers. Harsh bright morning sunlight, realistic mobile framing --ar 9:16 --style raw
```

### `election-demo/11-supervisor-logistics/north-central-images/`
```text
Candid vertical 9:16 handheld mobile photo taken at 11:50 AM at an LGA technical hub / RAC desk in Minna, Niger State, North-Central Nigeria. An INEC RAC technician wearing a green reflective vest examining three handheld BVAS tablets plugged into portable power banks on a wooden bench while a worried party supervisor stands nearby checking his watch. Bright afternoon shade, candid smartphone grain --ar 9:16 --style raw
```

### `election-demo/11-supervisor-logistics/south-west-images/`
```text
Candid vertical 9:16 smartphone photo taken at 7:45 AM outside a primary school RAC center in Ikeja, Lagos, South-West Nigeria. Crowded courtyard full of yellow and white commuter buses loading election materials, NYSC corps members carrying green ballot box bags, and party supervisors in polo shirts with lanyards observing dispatch checklists. Humid morning glare, slight motion blur, unedited phone look --ar 9:16 --style raw
```

### `election-demo/11-supervisor-logistics/south-east-images/`
```text
Candid vertical 9:16 mobile phone photo taken at 8:00 AM at a lush green school RAC center in Enugu State, South-East Nigeria. Pickup vans parked on red laterite earth beside palm trees as INEC staff hand out sealed black ballot box trunks and paper cartons to presiding officers while party supervisors observe and take notes. Warm tropical morning sun, raw smartphone aesthetic --ar 9:16 --style raw
```

### `election-demo/11-supervisor-logistics/south-south-images/`
```text
Candid vertical 9:16 smartphone photo taken at 7:40 AM at a waterside/town RAC center in Port Harcourt, Rivers State, South-South Nigeria. Damp asphalt loading bay where INEC ad-hoc staff in green vests wrap cardboard voting cubicles and material bags in waterproof plastic tarps before loading waiting buses and speedboats/vans while supervisors watch. Humid overcast morning light, authentic mobile photo --ar 9:16 --style raw
```

---

## Folder 12: `election-demo/12-supervisor-security/` (Collation Gate Security & Crowd Tension — Policy-Safe)

*(Prompts depict police/NSCDC patrol vans, crowd control cordons, and tense verbal disputes without graphic violence or close-up weapons.)*

### `election-demo/12-supervisor-security/north-west-images/`
```text
Candid vertical 9:16 smartphone photo taken at 9:45 PM outside a fenced LGA collation centre gate in Kano State, North-West Nigeria. Two parked police pickup patrol trucks with flashing blue-red roof lights illuminating a dusty street; uniformed officers standing behind a metal barrier keeping a noisy crowd of onlookers in kaftans back from the gate while accredited supervisors show lanyard badges to enter. Dark night mobile grain, realistic flash/headlight glare --ar 9:16 --style raw
```

### `election-demo/12-supervisor-security/north-east-images/`
```text
Candid vertical 9:16 handheld phone photo taken at 4:20 PM outside a ward collation building in Bauchi State, North-East Nigeria. Tense verbal standoff at a concrete archway: security personnel in dark uniforms standing shoulder-to-shoulder blocking an agitated crowd of men gesturing outside while a supervisor inside raises an ID card. Harsh late-afternoon dusty sun, slight camera shake --ar 9:16 --style raw
```

### `election-demo/12-supervisor-security/north-central-images/`
```text
Candid vertical 9:16 smartphone photo taken at 10:15 PM inside a crowded collation hall lobby in Lafia, Nasarawa State, North-Central Nigeria. Heated dispute near a collation desk: three party supervisors standing up waving folders and pointing toward an official while two unarmed NSCDC officers step between the table and onlookers to restore calm. Harsh fluorescent ceiling tubes, authentic mobile motion blur --ar 9:16 --style raw
```

### `election-demo/12-supervisor-security/south-west-images/`
```text
Shaky vertical 9:16 mobile phone photo taken at 9:30 PM outside a local council collation secretariat in Ibadan, Oyo State, South-West Nigeria. Parked security patrol vans with headlights lighting up concrete gates and crowds shouting behind iron railings, uniformed officers directing accredited vehicles through while a supervisor records from the sidewalk. Nighttime low-light smartphone noise and lens flare --ar 9:16 --style raw
```

### `election-demo/12-supervisor-security/south-east-images/`
```text
Candid vertical 9:16 smartphone photo taken at 8:50 PM at the entrance of an LGA collation hall in Owerri, Imo State, South-East Nigeria. Security patrol vehicles parked along red laterite shoulder beneath streetlights; police officers checking accreditation tags at a closed metal gate while anxious party supervisors wait in small groups under the veranda lights. Humid night haze, authentic raw smartphone capture --ar 9:16 --style raw
```

### `election-demo/12-supervisor-security/south-south-images/`
```text
Shaky vertical 9:16 handheld smartphone photo taken at 10:30 PM outside a town hall collation centre in Warri, Delta State, South-South Nigeria. Flashing amber and blue patrol lights reflecting on damp evening pavement, uniformed security officers standing guard in front of locked metal gates while agitated crowd members gesture from across the road and supervisors confer by the wall. Realistic night phone grain --ar 9:16 --style raw
```
