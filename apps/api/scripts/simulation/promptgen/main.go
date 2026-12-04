package main

import (
	"flag"
	"fmt"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// promptgen builds the election-demo folder tree (12 scenarios x North/South)
// and fills each folder with unique AI image prompts in prompt.txt.

// Holds the building blocks for one election-day scenario folder
type scenarioSpec struct {
	folder     string
	role       string // "agent" or "supervisor"
	weightType string // "active", "agent", "supervisor"
	times      []string
	cameras    []string
	actions    map[string][]string
	props      map[string][]string
	lighting   map[string][]string
}

// Holds regional details (places and crowds) for North or South Nigeria
type regionDNA struct {
	slug       string
	settings   []string
	crowds     []string
	indoorHall []string
	racSites   []string
}

// North and South Nigeria location and crowd descriptions
var regions = []regionDNA{
	{
		slug: "north",
		settings: []string{
			"at a dusty sun-baked public primary school courtyard with ochre concrete walls and neem trees in Northern Nigeria",
			"outside a chalky-white government school veranda with corrugated zinc roofing and sparse acacia shade in Northern Nigeria",
			"at an open-space neighborhood square on pale sandy earth beside low mud-plastered compound walls in Northern Nigeria",
			"inside a fenced community school yard with red-brown laterite dirt and wide mango trees in Northern Nigeria",
			"along a quiet semi-urban primary school perimeter with metal iron gates and flat-roofed classroom blocks in Northern Nigeria",
			"at an open courtyard polling point beside small zinc-roofed roadside stalls and dry grass edges in Northern Nigeria",
			"outside a weathered public secondary school block with concrete pillars and dusty shade trees in Northern Nigeria",
			"at a rural village school open ground surrounded by dry savanna earth and low stone seating blocks in Northern Nigeria",
		},
		crowds: []string{
			"separate orderly lines of men in white and sky-blue kaftans with embroidered Kufi caps and women in colorful hijabs and wrappers",
			"local voters in long babbar riga gowns, modest veils, and bright atamfa fabrics standing patiently",
			"male voters in striped kaftans and skull caps alongside a separate shaded cluster of women in modest hijabs and abayas",
			"mixed Northern community voters wearing casual shirts, flowing tunics, headscarves, and plastic sandals",
			"men in embroidered caps and long tunics waiting calmly opposite women seated in vibrant printed wrappers and veils",
			"everyday Nigerian citizens in kaftans, polo tees, and modest headscarves holding green PVC voter cards",
			"older men in traditional flowing robes and young voters in simple collared shirts and caps",
			"patient community residents wearing patterned wrappers, hijabs, and neat kaftans",
		},
		indoorHall: []string{
			"inside a spacious fluorescent-lit local government town hall with cream concrete walls in Northern Nigeria",
			"inside a bright council secretariat auditorium with rows of white plastic chairs in Northern Nigeria",
			"inside a crowded public assembly hall with overhead tube lights and wooden stage tables in Northern Nigeria",
			"inside a fenced civic collation center with tiled floors and ceiling fans in Northern Nigeria",
		},
		racSites: []string{
			"inside a wide sandy primary school RAC staging compound lined with white commercial buses and pickup vans in Northern Nigeria",
			"along a shaded concrete school veranda at a Northern Nigerian INEC Registration Area Centre",
			"at an open gravel dispatch yard outside a local council secretariat in Northern Nigeria",
			"under tall neem trees inside a busy Northern Nigerian RAC distribution compound",
		},
	},
	{
		slug: "south",
		settings: []string{
			"at a lush tropical public primary school courtyard with rich red laterite earth and tall oil palm trees in Southern Nigeria",
			"inside a bustling concrete community school compound with weathered painted walls and metal burglar-proof bars in Southern Nigeria",
			"at a shaded town hall veranda surrounded by green mango trees and damp red-clay ground in Southern Nigeria",
			"along a lively neighborhood school field bordered by palm fronds and concrete perimeter fences in Southern Nigeria",
			"at a paved community civic center courtyard with parked motorcycles in the far street background in Southern Nigeria",
			"outside a cream-and-green painted primary school block with wide zinc eaves and tropical shrubs in Southern Nigeria",
			"at an open village square polling ground shaded by broad breadfruit and palm trees in Southern Nigeria",
			"in a dense semi-urban school yard with worn asphalt edges and concrete benches in Southern Nigeria",
		},
		crowds: []string{
			"Southern Nigerian voters in casual t-shirts, polo shirts, jeans, and colorful Ankara wrappers and headties",
			"everyday residents wearing lightweight cotton shirts, baseball caps, sunglasses, and vibrant patterned skirts",
			"lively neighborhood voters in casual streetwear, collared tees, and traditional Ankara blouses carrying small umbrellas",
			"men in short-sleeved native shirts and casual tees alongside women in bright wrappers and headscarves",
			"young adults in sneakers and t-shirts mixed with elders wearing traditional wrappers, caps, and glasses",
			"patient local residents in relaxed coastal casual wear holding PVC voter cards and water sachets",
			"orderly crowds in bright Ankara prints, polo shirts, and sun hats fanning themselves with flyers",
			"community voters in everyday shirts, dresses, and headties chatting softly in line",
		},
		indoorHall: []string{
			"inside a humid bright fluorescent-lit council town hall with spinning ceiling fans in Southern Nigeria",
			"inside a crowded local government secretariat auditorium with long folding tables in Southern Nigeria",
			"inside a painted community civic hall with overhead tube lights and metal window louvers in Southern Nigeria",
			"inside a bustling municipal hall packed with plastic chairs and official collation desks in Southern Nigeria",
		},
		racSites: []string{
			"at a damp asphalt RAC staging bay outside a Southern Nigerian council hall with commuter buses waiting",
			"inside a palm-bordered red-earth primary school RAC yard in Southern Nigeria",
			"along a zinc-roofed veranda loading zone at a Southern Nigerian INEC Registration Area Centre",
			"in a busy paved school courtyard lined with pickup vans and dispatch buses in Southern Nigeria",
		},
	},
}

// Normal daytime phone camera styles
var commonCameras = []string{
	"Vertical 9:16 candid handheld smartphone photo taken on an Infinix Note phone at eye level",
	"Vertical 9:16 raw mobile phone photo snapped on a Tecno Camon camera at chest height",
	"Vertical 9:16 unedited handheld smartphone picture taken on a Samsung Galaxy A-series phone",
	"Vertical 9:16 slightly tilted candid phone photo captured from behind a voter's shoulder",
	"Vertical 9:16 casual handheld Android phone snapshot taken from a standing agent's viewpoint",
	"Vertical 9:16 quick documentary smartphone photo taken from a seated plastic chair angle",
	"Vertical 9:16 handheld mobile camera photo framed from the edge of a shaded veranda step",
	"Vertical 9:16 raw smartphone snapshot with slight natural off-center framing",
	"Vertical 9:16 candid phone camera capture taken at arm's length beside the queue",
	"Vertical 9:16 realistic budget smartphone photo showing slight motion blur on walking bystanders",
}

// Hurried/shaky phone camera styles for emergencies
var shakyCameras = []string{
	"Vertical 9:16 shaky urgent smartphone photo taken mid-stride on an Android phone",
	"Vertical 9:16 tilted handheld mobile snapshot captured hurriedly from behind a concrete pillar",
	"Vertical 9:16 raw candid phone photo taken from 20 meters away with noticeable handheld motion blur",
	"Vertical 9:16 hurried smartphone camera shot framed hastily from a veranda doorway",
	"Vertical 9:16 slightly out-of-focus urgent mobile photo snapped from across the compound",
	"Vertical 9:16 uneven chest-height smartphone capture with natural JPEG compression grain",
}

// Evening/dark phone camera styles for counting and late collation
var lowLightCameras = []string{
	"Vertical 9:16 low-light smartphone photo taken on a budget Android phone with natural sensor grain",
	"Vertical 9:16 evening handheld mobile shot lit by mixed twilight and phone flashlights",
	"Vertical 9:16 raw dusk smartphone capture showing warm flashlight glare and deep ambient shadows",
	"Vertical 9:16 handheld phone camera photo under rechargeable LED lantern light with realistic noise",
	"Vertical 9:16 slightly grainy twilight smartphone photo taken closely over the crowd's shoulders",
	"Vertical 9:16 unedited night-time mobile photo with bright torch reflections and soft motion blur",
}

// All 12 election-day scenarios (8 agent + 4 supervisor)
var scenarios = []scenarioSpec{
	{
		folder:     "1-just-arrived",
		role:       "agent",
		weightType: "agent",
		times:      []string{"at 7:10 AM", "at 7:20 AM", "at 7:30 AM", "at 7:40 AM"},
		cameras:    commonCameras,
		actions: map[string][]string{
			"north": {
				"as a polling agent arrives at the open school gate with an empty polling courtyard ahead",
				"showing an early cluster of voters waiting calmly before INEC staff arrive",
				"looking across quiet shaded concrete steps where early citizens hold their PVC cards",
				"capturing the peaceful empty polling veranda just after morning check-in",
				"with ten early residents chatting quietly by the gate ahead of booth setup",
				"showing voters seated on low concrete ledges waiting for the INEC bus",
				"looking toward the empty shaded space under a neem tree designated for the polling table",
				"showing calm early arrival atmosphere with motorcycles passing on the far road",
			},
			"south": {
				"as a polling agent walks into the empty school compound ahead of INEC officials",
				"showing a small morning group of early voters standing quietly near the veranda steps",
				"looking across quiet red-earth grounds before canopies or ballot boxes arrive",
				"capturing early residents waiting patiently along a shaded concrete wall with PVC cards",
				"with fifteen early voters sitting on wooden benches under trees ahead of setup",
				"showing peaceful early arrival mood with morning dew still visible on nearby leaves",
				"looking down the quiet entrance walkway as early voters trickle into the school yard",
				"showing a calm neighborhood polling gate just after the party agent checked in",
			},
		},
		props: map[string][]string{
			"north": {
				"with a folded plastic mat and small water kettle beside the wall",
				"with empty wooden school benches lined neatly along the veranda",
				"showing an accreditation lanyard corner and a voter card in the foreground",
				"with faint chalk markings visible on the concrete classroom pillar",
				"with early sunlight glinting off the metal school gate",
				"with dusty bicycle tracks across the pale sandy ground",
			},
			"south": {
				"with empty wooden classroom benches stacked near the veranda door",
				"with folded compact umbrellas and bottled water held by early voters",
				"showing a polling agent's plastic clipboard edge in the lower foreground",
				"with damp patches on the ground from overnight tropical humidity",
				"with parked bicycles and a plastic cooler waiting by the fence",
				"with faded paper flyers peeling softly off the concrete pillar",
			},
		},
		lighting: map[string][]string{
			"north": {
				"soft golden early-morning Sahelian sunlight casting long crisp shadows",
				"cool crisp morning daylight with pale dry dust haze in the distance",
				"warm low-angle sunrise light hitting the ochre classroom walls",
				"bright clear morning sky with gentle breeze moving tree leaves",
			},
			"south": {
				"soft hazy tropical morning light filtering gently through palm fronds",
				"mild overcast humid morning glow with soft shadows across the courtyard",
				"warm early-morning sunlight breaking through scattered coastal clouds",
				"fresh morning tropical daylight with gentle dappled tree shade",
			},
		},
	},
	{
		folder:     "2-not-started",
		role:       "agent",
		weightType: "agent",
		times:      []string{"at 8:00 AM", "at 8:10 AM", "at 8:20 AM", "at 8:35 AM"},
		cameras:    commonCameras,
		actions: map[string][]string{
			"north": {
				"showing two NYSC ad-hoc corps members in green INEC reflective vests unpacking blue translucent ballot boxes beside a plastic table",
				"as an INEC presiding officer unfolds cardboard voting cubicles while early voters watch eagerly",
				"showing voters lined up along the wall awaiting the arrival of INEC officials from the RAC",
				"as an ad-hoc staff member pastes the printed voter register paper list onto a concrete school pillar",
				"showing a uniformed unarmed NSCDC officer standing calmly beside an empty INEC canopy table awaiting materials",
				"as voters gather neatly to check their names on the wall-mounted register ahead of poll opening",
				"showing INEC officials arranging plastic chairs, ink pads, and ballot box seals under a neem tree",
				"as party agents observe NYSC staff carrying sealed black material trunks onto the veranda",
			},
			"south": {
				"showing NYSC corps members in green INEC reflective vests setting up a green canopy tent and cardboard voting booths",
				"as INEC officials unpack translucent plastic ballot boxes from a white minibus across the yard",
				"showing voters checking their names calmly on the printed voter register pasted on a concrete wall",
				"as an INEC presiding officer arranges ballot booklets, stamp pads, and a BVAS case on a folding table",
				"showing early voters forming an orderly line along the veranda while awaiting RAC material dispatch",
				"as a uniformed police officer stands quietly beside the empty polling table ahead of accreditation",
				"showing ad-hoc staff assembling two cardboard privacy cubicles on a shaded concrete veranda",
				"as party agents wearing lanyard tags stand near the wooden desk observing morning material verification",
			},
		},
		props: map[string][]string{
			"north": {
				"with folded cardboard voting screens, red plastic seals, and bundled register sheets on the table",
				"with a green INEC reflective vest and white plastic chairs arranged neatly in the shade",
				"with a black protective BVAS carrying case resting beside a thermos flask",
				"with chalk boundary lines drawn across the sandy courtyard floor",
				"with sealed brown paper envelopes and marker pens laid out on the folding table",
				"with parked commercial motorcycles waiting outside the open perimeter gate",
			},
			"south": {
				"with transparent ballot boxes with green lids stacked beside folded cardboard cubicles",
				"with a canopy rope tied securely to a veranda pillar and plastic chairs aligned",
				"with clipboards, ink pads, and sealed material sacks resting on a wooden bench",
				"with open sun umbrellas and water bottles held by patient morning voters",
				"with a small white INEC bus visible near the school driveway behind the queue",
				"with laminated accreditation badges hanging around seated party agents' necks",
			},
		},
		lighting: map[string][]string{
			"north": {
				"bright clear morning sunlight casting sharp shadows across the sandy yard",
				"warm Sahelian morning glare with slight lens flare on the mobile camera",
				"crisp morning daylight under hazy pale blue skies",
				"dappled morning shade beneath broad neem branches",
			},
			"south": {
				"warm humid tropical morning daylight glinting off zinc roofs",
				"bright hazy overcast morning sky with soft even natural lighting",
				"dappled golden sunlight passing through tall oil palm fronds",
				"fresh morning brightness with slight humid glare off concrete pavement",
			},
		},
	},
	{
		folder:     "3-active",
		role:       "agent",
		weightType: "active",
		times:      []string{"at 9:30 AM", "at 10:15 AM", "at 11:00 AM", "at 11:45 AM", "at 12:30 PM", "at 1:20 PM"},
		cameras:    commonCameras,
		actions: map[string][]string{
			"north": {
				"showing smooth peaceful voting with orderly dual queues stretching across the courtyard toward the INEC canopy",
				"capturing a voter in a kaftan receiving an inked thumb check while an NYSC official holds a handheld BVAS tablet",
				"showing an INEC corps member raising a BVAS biometric tablet for facial verification in front of a patient voter",
				"as a voter steps out from behind the cardboard voting cubicle and drops a folded ballot into the translucent box",
				"showing high voter turnout with long calm lines waiting patiently under bright morning shade",
				"showing low calm afternoon turnout with a steady trickling flow of voters at the accreditation desk",
				"as an elderly voter is courteously guided to the front of the queue for priority voting by an NYSC official",
				"showing slow BVAS fingerprint accreditation as an official wipes a voter's thumb and retries capture",
				"with seated party agents wearing accreditation lanyards watching intently beside the sealed ballot box",
				"showing a uniformed unarmed police officer standing calmly near the entrance maintaining orderly queue spacing",
				"as a young voter displays his green PVC card at the register verification desk before taking a ballot",
				"showing female voters in vibrant hijabs queuing calmly along the shaded side of the classroom block",
			},
			"south": {
				"showing smooth peaceful voting with an orderly single-file queue winding across the school courtyard",
				"capturing an NYSC official in a green INEC vest scanning a voter's PVC card on a handheld BVAS device",
				"showing high voter turnout with a long lively queue standing calmly beneath sun umbrellas and trees",
				"as a voter steps behind the cardboard INEC privacy booth to thumbprint a ballot paper",
				"showing a citizen dropping a folded paper ballot through the green lid of a translucent ballot box",
				"as an elderly woman or pregnant mother is escorted to the front for priority voting",
				"showing slow BVAS biometric accreditation as an official tilts the tablet screen away from sun glare",
				"showing calm low afternoon turnout with three voters at the verification table and relaxed bystanders",
				"with seated party agents observing calmly from plastic chairs beside the INEC table",
				"showing a uniformed police officer standing watch near the ballot box while voting proceeds smoothly",
				"as an INEC clerk dips a voter's index finger into indelible ink beside the register book",
				"showing citizens seated on benches chatting peacefully while waiting their turn to be accredited",
			},
		},
		props: map[string][]string{
			"north": {
				"with a green INEC banner visible along the canopy edge and plastic water jugs nearby",
				"with translucent green-lidded ballot boxes, ink bottle, and tally clipboards on the folding table",
				"with a small black power bank wired to the BVAS tablet resting on the desk",
				"with woven prayer mats and wooden benches arranged along the shaded wall",
				"with voters fanning themselves using laminated voter cards in the midday heat",
				"with a cardboard voting booth weighted down with two smooth stones against the breeze",
			},
			"south": {
				"with colorful open umbrellas shading voters and a cooler of water sachets beside the wall",
				"with translucent ballot boxes sealed with red tags and cardboard voting cubicles nearby",
				"with a handheld BVAS tablet connected to a portable power bank on the wooden table",
				"with seated agents holding pens, tally pads, and small plastic water bottles",
				"with bicycles and commuter motorcycles parked neatly outside the school gate",
				"with a green INEC reflective vest and laminated observer badges visible in mid-frame",
			},
		},
		lighting: map[string][]string{
			"north": {
				"harsh bright Sahelian midday sunlight casting crisp dark shadows on pale dirt",
				"warm dusty noon glare with slight atmospheric haze and bright highlights",
				"dappled afternoon shade beneath broad neem branches mixed with bright sunlit patches",
				"bright overhead sun causing natural phone camera highlight clipping on white fabrics",
				"warm late-morning daylight with crisp contrast across concrete walls",
				"hazy Harmattan-tinted afternoon light softening the distant tree line",
			},
			"south": {
				"warm humid tropical sunlight with bright glare off concrete surfaces",
				"bright hazy overcast sky casting soft even daylight over the lively crowd",
				"dappled midday shade under oil palm fronds mixed with bright sunlit patches",
				"intense tropical noon light with slight lens flare and realistic skin sheen",
				"warm afternoon sun breaking through heavy cumulus clouds",
				"humid coastal daylight with subtle lens haze and vivid fabric colors",
			},
		},
	},
	{
		folder:     "4-suspended",
		role:       "agent",
		weightType: "agent",
		times:      []string{"at 11:50 AM", "at 12:30 PM", "at 1:15 PM", "at 1:45 PM"},
		cameras:    commonCameras,
		actions: map[string][]string{
			"north": {
				"showing voting temporarily paused as an NYSC presiding officer holds a frozen BVAS tablet plugged into a power bank",
				"as a technician or presiding officer inspects a malfunctioning BVAS battery while waiting voters lean in impatiently",
				"showing voting paused due to a ballot paper shortage with an INEC official speaking urgently on a mobile phone",
				"as two NYSC officials and a security officer raise their hands calmly to restore crowd order on an agitated queue",
				"showing impatient voters holding PVC cards gathered closely around a quiet polling desk awaiting a replacement BVAS",
				"as sudden dusty gusty winds force INEC staff to temporarily secure loose register papers and pause accreditation",
				"showing voters sitting frustrated on benches under shade while polling materials await resupply from the RAC",
				"as party agents confer calmly with the presiding officer beside a paused ballot box during a technical downtime",
			},
			"south": {
				"from beneath a zinc-roofed veranda as sudden heavy tropical rain pours across the courtyard, forcing INEC staff to shelter the ballot box",
				"showing soaked voters huddled under classroom eaves with open umbrellas while rain puddles flood the dirt field",
				"as an NYSC presiding officer taps an unresponsive BVAS tablet screen while impatient voters gather around the table",
				"showing INEC officials wrapping cardboard voting cubicles and ballot boxes in clear plastic sheets during heavy downpour",
				"as two corps members and an unarmed police officer gesture calmly to pause the queue and restore orderly spacing",
				"showing voting halted temporarily due to depleted ballot booklets while officials phone the RAC coordinator",
				"as frustrated voters hold up PVC cards near the shaded table waiting for a BVAS technician to arrive",
				"showing an empty wet courtyard mid-rainstorm while voters wait calmly on the concrete veranda steps",
			},
		},
		props: map[string][]string{
			"north": {
				"with a dead BVAS screen, tangled USB charging cable, and open folder on the plastic table",
				"with a sealed ballot box sitting untouched beside stacked empty wooden chairs",
				"with voters waving PVC cards and pointing watches in mild frustration",
				"with a small black power bank and pen resting beside the closed voter register",
				"with dusty wind kicking up dry leaves near the shaded veranda steps",
				"with bottled water and paper notebooks held by seated party agents",
			},
			"south": {
				"with clear waterproof polythene sheets draped hastily over the ballot box and paper stacks",
				"with wet concrete pavement, splashing raindrops, and dripping zinc eaves in the foreground",
				"with a BVAS device plugged into a power bank beneath a shaded green canopy",
				"with crowded wet umbrellas tilted along the classroom veranda railing",
				"with empty cardboard booths tucked inside the classroom doorway out of the rain",
				"with muddy rainwater streams running across red laterite earth in the background",
			},
		},
		lighting: map[string][]string{
			"north": {
				"harsh blinding midday Sahelian sun creating deep high-contrast shadows",
				"hazy dusty afternoon glare with warm tones and slight camera shake",
				"bright overhead sun reflecting off plastic table surfaces",
				"warm restless noon light with swirling dust particles in the air",
			},
			"south": {
				"dark overcast storm clouds casting moody cool gray rainy daylight",
				"humid misty afternoon light with visible rain streaks against dark foliage",
				"heavy dull tropical overcast tones with glistening wet surfaces",
				"bright humid midday glare under thick clouds between sudden showers",
			},
		},
	},
	{
		folder:     "5-disrupted",
		role:       "agent",
		weightType: "agent",
		times:      []string{"at 12:40 PM", "at 1:25 PM", "at 2:05 PM"},
		cameras:    shakyCameras,
		actions: map[string][]string{
			"north": {
				"showing the chaotic aftermath of a polling disruption with overturned white plastic chairs lying in pale kicked-up dust",
				"as voters hurry rapidly away toward the school gate past a tipped-over folding table and scattered blank papers",
				"showing a tilted green INEC canopy pole and collapsed cardboard booth in an abruptly emptied courtyard",
				"as two NYSC corps members in green vests hurriedly carry a sealed BVAS protective case inside a classroom door for safety",
				"showing uniformed security officers stepping forward and waving people clear of the disrupted polling perimeter",
				"looking across scattered water sachets and knocked-over benches after hoodlums dispersed the afternoon queue",
				"as remaining party agents rush behind a concrete veranda wall while dust settles across the empty compound",
				"showing the polling unit shut down and cleared out with security personnel standing guard by the closed gate",
			},
			"south": {
				"showing overturned plastic chairs and a knocked-over wooden INEC table on red earth after a sudden crowd dispersal",
				"as residents hurry rapidly down the street past parked motorcycles away from the disrupted polling unit",
				"showing a collapsed cardboard voting booth and scattered blank papers blowing across wet concrete pavement",
				"as two NYSC officials in green reflective vests carry a blue storage trunk swiftly indoors for safekeeping",
				"showing uniformed security personnel rushing into the frame toward an emptied courtyard after a disruption",
				"looking from a veranda doorway across tipped canopy poles and scattered water sachets on red laterite dirt",
				"as anxious bystanders retreat behind a compound fence while security vehicles pull up near the gate",
				"showing an abandoned polling station shut down early with torn boundary tape fluttering in the breeze",
			},
		},
		props: map[string][]string{
			"north": {
				"with kicked-up dust clouds, overturned chairs, and scattered loose blank sheets on pale dirt",
				"with a crooked INEC canopy frame and dropped sandals in the middle of the yard",
				"with classroom metal doors swung half-shut and broken plastic chair legs nearby",
				"with a fallen laminated badge and crumpled flyers in the foreground",
			},
			"south": {
				"with tipped plastic chairs, spilled water sachets, and scattered papers across damp red dirt",
				"with snapped yellow boundary tape trailing across the concrete compound steps",
				"with dropped umbrellas and overturned wooden benches beside palm trees",
				"with security patrol vehicle headlights glowing faintly near the outer road",
			},
		},
		lighting: map[string][]string{
			"north": {
				"harsh bright afternoon sun cutting through swirling dust with strong motion blur",
				"blinding dry daylight causing slight camera overexposure and shaky framing",
				"warm dusty afternoon sun with long dramatic shadows across the emptied yard",
			},
			"south": {
				"humid overcast afternoon light with heavy motion blur from sudden movement",
				"bright afternoon tropical glare with unsteady framing and mobile grain",
				"dim shadowed veranda tones contrasting with bright outdoor sunlight",
			},
		},
	},
	{
		folder:     "6-concluded",
		role:       "agent",
		weightType: "agent",
		times:      []string{"at 2:35 PM", "at 2:45 PM", "at 2:55 PM", "at 3:10 PM"},
		cameras:    commonCameras,
		actions: map[string][]string{
			"north": {
				"showing a uniformed security officer standing directly behind the very last voter in line to mark the 2:30 PM queue cutoff",
				"as the final remaining voter in a kaftan drops a ballot paper into the translucent ballot box at close of polls",
				"showing an INEC presiding officer using a marker and stamp to cancel and bind thick bundles of unused ballot papers",
				"as an NYSC official applies red plastic security seals to close the ballot box slot before counting begins",
				"showing the empty voter queue perimeter taped off while seated party agents watch unused materials being packed",
				"as an INEC clerk neatly folds down the cardboard voting cubicles now that voting has officially concluded",
				"showing a peaceful small crowd sitting patiently along the shaded wall waiting for sorting and counting to start",
				"as the presiding officer holds up the cancelled unused ballot booklet in clear view of accredited party agents",
			},
			"south": {
				"showing a police officer standing behind the last two voters in line marking the official cutoff time",
				"as the final voter casts a ballot into the translucent box before the presiding officer seals the lid",
				"showing an INEC official in a green vest stamping and cancelling unused ballot booklets in front of party agents",
				"as NYSC staff snap red plastic security seals onto the ballot box slot ahead of public sorting",
				"showing collapsed cardboard voting booths leaning against the wall while citizens wait calmly for counting",
				"as party agents lean over the table verifying the serial stack of unused cancelled ballot papers",
				"showing a relaxed late-afternoon crowd seated on benches and plastic chairs ready for ballot boxes to open",
				"as an official packs ink pads and unused stationary into a green INEC bag at close of polls",
			},
		},
		props: map[string][]string{
			"north": {
				"with thick cancelled ballot bundles, red security seals, and marker pens on the folding table",
				"with collapsed cardboard screens resting neatly beside the sealed ballot box",
				"with a wristwatch or phone time glimpse and clipboards held by seated agents",
				"with empty plastic chairs lined calmly along the sunlit concrete wall",
			},
			"south": {
				"with red plastic seals, stamp ink pad, and bundled unused booklets on the wooden desk",
				"with folded voting cubicles leaning neatly beside palm-shaded benches",
				"with water bottles, tally notebooks, and party badges clearly visible on the table",
				"with calm late-afternoon voters chatting beside open umbrellas",
			},
		},
		lighting: map[string][]string{
			"north": {
				"warm golden late-afternoon Sahelian sun casting soft angled shadows",
				"clear late-afternoon brightness with mellow warm dust glow",
				"long warm shadows stretching across the pale sandy school yard",
			},
			"south": {
				"warm late-afternoon tropical sunlight glowing softly through palm leaves",
				"mellow golden afternoon daylight with gentle humid haze",
				"calm late-afternoon overcast light with soft warm shadows",
			},
		},
	},
	{
		folder:     "7-counting-sorting",
		role:       "agent",
		weightType: "agent",
		times:      []string{"at 4:30 PM", "at 5:05 PM", "at 5:35 PM", "at 6:00 PM"},
		cameras:    lowLightCameras,
		actions: map[string][]string{
			"north": {
				"showing a wide circle of voters watching closely as an NYSC official holds up an unfolded thumbprinted ballot paper above sorted stacks",
				"as INEC officials empty the translucent ballot box onto a long table and begin sorting papers into party piles",
				"showing citizens shining glowing smartphone flashlights onto neatly separated ballot stacks during dusk counting",
				"as a presiding officer counts ballots aloud one by one while attentive party agents mark their tally sheets",
				"showing officials and agents carefully inspecting a contested or smudged thumbprint ballot under lantern light",
				"as small smooth stones hold down separated paper ballot stacks on the outdoor table against the evening breeze",
				"showing a crowded peaceful ring of citizens leaning forward eagerly to witness public sorting in the open air",
				"as two NYSC staff tally sorted party bundles side by side under rechargeable LED work lights",
			},
			"south": {
				"showing dozens of neighborhood residents shining phone flashlights onto a wooden table covered in sorted ballot stacks",
				"as an INEC presiding officer holds a thumbprinted paper ballot high into lantern light for the crowd to verify",
				"showing two NYSC officials in green vests sorting emptied ballots into separated piles in full public view",
				"as citizens and party agents lean closely around the table counting aloud together during dusk tallying",
				"showing a brief animated discussion as officials examine a disputed ballot paper under bright smartphone torches",
				"as party agents hold clipboards and pens tracking every tallied bundle illuminated by rechargeable LED lamps",
				"showing a lively crowd watching calmly behind a rope perimeter as sorted ballot bundles are stacked neatly",
				"as counting continues smoothly into early darkness under a bare veranda bulb and glowing phone screens",
			},
		},
		props: map[string][]string{
			"north": {
				"with small stones weighting down neat paper piles beside an opened empty translucent ballot box",
				"with glowing smartphone flashlights, rechargeable LED lanterns, and tally clipboards",
				"with green INEC reflective vests catching bright torch reflections in the dusk",
				"with pen-marked tally sheets resting on the edge of the plastic table",
			},
			"south": {
				"with an opened empty translucent ballot box beside stacks of unfolded paper ballots",
				"with glowing phone torches, white LED camp lanterns, and wooden counting benches",
				"with agents' clipboards, ballpoint pens, and reflective green INEC vests visible",
				"with warm yellow overhead veranda bulb light mixing with cool white phone beams",
			},
		},
		lighting: map[string][]string{
			"north": {
				"deep warm golden-hour fading into indigo twilight with sharp flashlight beam glare",
				"dim dusk ambient sky lit predominantly by crisp white smartphone torches and LED lamps",
				"moody twilight shadows with authentic high-ISO smartphone sensor grain",
			},
			"south": {
				"deep humid tropical twilight illuminated by harsh bright phone flashlights and lanterns",
				"dark evening shadows contrasting sharply with bright torch reflections on paper stacks",
				"warm fading dusk sky behind dark palm silhouettes and noisy low-light mobile grain",
			},
		},
	},
	{
		folder:     "8-results-declared",
		role:       "agent",
		weightType: "agent",
		times:      []string{"at 6:15 PM", "at 6:30 PM", "at 6:50 PM"},
		cameras:    lowLightCameras,
		actions: map[string][]string{
			"north": {
				"showing an INEC presiding officer standing beside the table holding a clipboard and announcing final totals aloud to a cheering crowd",
				"as smiling party agents lean over a lantern-lit table signing duplicate carbon-copy result booklets with blue pens",
				"showing happy voters clapping and raising phones to record the presiding officer reading the unit tally aloud",
				"as an NYSC official stamps folded duplicate paper copies and hands them across the table to accredited party agents",
				"showing citizens gathered peacefully outside a classroom wall where an official stands taping up an out-of-focus paper sheet in the distance",
				"as party agents and INEC staff shake hands warmly beside the sealed ballot box after result declaration concluded",
				"showing a joyful evening crowd waving hands and celebrating calmly after final figures were called out aloud",
				"as an agent holds up a folded carbon-copy sheet with a thumbs-up while the background crowd applauds",
			},
			"south": {
				"showing an elated crowd cheering with raised hands and phone torches as the presiding officer reads final vote figures aloud",
				"as party agents in lanyards take turns signing duplicate paper booklets under bright LED lanterns at the table",
				"showing smiling party agents shaking hands with the NYSC presiding officer right after official scores were declared",
				"as an agent holds a folded duplicate sheet in hand giving a calm thumbs-up while citizens clap behind him",
				"showing an INEC official stepping down from a bench after pasting a distant blurred paper sheet on the concrete wall",
				"as happy neighborhood residents record on smartphones and cheer warmly around the lantern-lit declaration table",
				"showing NYSC staff packing sealed boxes and pens away while agents celebrate a peaceful conclusion",
				"as citizens disperse happily into the twilight street chatting excitedly after the result announcement",
			},
		},
		props: map[string][]string{
			"north": {
				"with a red rubber stamp, blue ballpoint pens, and folded carbon-copy booklets angled away from readable focus",
				"with glowing smartphone screens held up by recording bystanders and a sealed ballot box",
				"with rechargeable white LED lanterns sitting beside a clipboard on the table",
				"with green INEC vests and laminated agent badges catching warm flash glare",
			},
			"south": {
				"with folded paper booklets, blue pens, and a rubber stamp pad angled out of readable focus",
				"with bright smartphone flashlights, cheering raised hands, and packed ballot boxes",
				"with two glowing rechargeable LED lanterns illuminating smiling faces around the table",
				"with lanyard tags, clipboards, and packed green INEC bags on the veranda bench",
			},
		},
		lighting: map[string][]string{
			"north": {
				"deep twilight sky lit by warm mobile camera flash and bright LED lanterns",
				"dark evening courtyard with high-contrast torch glare and natural low-light mobile noise",
				"fading dusk horizon behind silhouettes and bright smartphone flash illumination",
			},
			"south": {
				"nighttime tropical courtyard lit by bright smartphone flashlights and warm LED lamps",
				"dark evening background with lively camera flash reflections and authentic mobile grain",
				"warm lantern light mixing with cool white phone beams and deep evening shadows",
			},
		},
	},
	{
		folder:     "9-supervisor-collation-centre",
		role:       "supervisor",
		weightType: "supervisor",
		times:      []string{"at 9:45 PM", "at 10:30 PM", "at 11:20 PM", "at 12:15 AM"},
		cameras:    commonCameras,
		actions: map[string][]string{
			"north": {
				"showing long folding tables stacked with sealed brown INEC result envelopes as collation officers sort ward submissions",
				"as a Nigerian collation officer speaks into a handheld microphone at a front table flanked by INEC staff in green vests",
				"showing rows of party supervisors in kaftans and Kufi caps seated on plastic chairs taking notes on tally pads",
				"as tired ward collation officers verify incoming sealed result bags while uniformed police officers stand guard by the doors",
				"showing party supervisors standing in a tense cluster comparing handwritten tally pads during a result objection",
				"as collation staff pass official pink and white collation binders across the central verification table",
				"showing supervisors checking laptops and clipboards in the front row while ward totals are announced",
				"as a collation officer signs and seals final ward/LGA collation bundles at the conclusion of night tallying",
			},
			"south": {
				"showing long folding tables covered in brown tamper-evident INEC result bags, calculators, and official binders",
				"as a collation officer announces ward figures into a microphone while attentive party supervisors mark tally sheets",
				"showing rows of party supervisors in lanyards, shirts, and Ankara outfits seated intently facing the stage desk",
				"as tired collation staff sort thick stacks of brown INEC envelopes beneath spinning ceiling fans",
				"showing party supervisors standing up beside the front table pointing at tally pads during a formal objection",
				"as uniformed security personnel stand quietly along the side aisle watching over night-time collation",
				"showing supervisors huddled around laptops and smartphones cross-checking incoming field figures",
				"as collation officers wrap up late-night collation and exchange signed duplicate copies with party supervisors",
			},
		},
		props: map[string][]string{
			"north": {
				"with stacked brown INEC envelopes, calculators, bottled water, and handwritten tally pads",
				"with wired microphones, green INEC vests, and rows of white plastic chairs",
				"with laptops, power extension cords, and laminated supervisor accreditation tags",
			},
			"south": {
				"with tamper-evident brown result sacks, calculators, clipboards, and plastic water bottles",
				"with standing pedestal fans, corded microphones, and green INEC vests",
				"with open laptops, notebooks, and bright lanyard tags worn by seated supervisors",
			},
		},
		lighting: map[string][]string{
			"north": {
				"bright harsh overhead white fluorescent ceiling tubes with slight indoor phone glare",
				"flat bright municipal hall lighting with subtle fluorescent flicker and night fatigue",
				"cool fluorescent tube light reflecting off plastic chairs and tabletops",
			},
			"south": {
				"harsh white fluorescent auditorium lighting with slight humid indoor lens flare",
				"bright overhead tube lights casting even reflections across busy collation tables",
				"cool indoor fluorescent glow mixed with bright smartphone and laptop screens",
			},
		},
	},
	{
		folder:     "10-supervisor-field-monitoring",
		role:       "supervisor",
		weightType: "supervisor",
		times:      []string{"at 10:40 AM", "at 11:30 AM", "at 12:50 PM", "at 2:00 PM"},
		cameras:    commonCameras,
		actions: map[string][]string{
			"north": {
				"from a visiting supervisor's POV showing an accredited polling agent presenting a morning checklist beside a shaded courtyard",
				"showing a ward supervisor conferring calmly with a polling agent near the outer school fence while voting flows behind them",
				"capturing a quiet low-turnout polling unit during routine supervisor inspection with voters seated calmly in the shade",
				"showing a field supervisor greeting two polling agents holding notebooks as orderly queues proceed under an INEC canopy",
				"from near a parked white sedan outside a school compound showing smooth voting operations in the mid-distance",
				"showing a supervisor handing a spare power bank or water bottle to a polling agent during midday field support",
			},
			"south": {
				"from a visiting supervisor's POV chatting briefly with an accredited polling agent wearing a lanyard badge near the gate",
				"showing a field supervisor reviewing turnout checklists with two local agents beside a shaded school veranda",
				"capturing a quiet low-turnout afternoon unit during routine supervisor inspection while INEC staff sit calmly",
				"showing a ward supervisor stepping off a parked vehicle or motorcycle to inspect an orderly active polling queue",
				"from the perimeter rope showing peaceful voting under a green canopy during a scheduled supervisor check-in",
				"showing a supervisor checking in with a replacement agent holding a clipboard beside palm-shaded benches",
			},
		},
		props: map[string][]string{
			"north": {
				"with a supervisor's clipboard edge, laminated ID badge, and parked sedan door frame in the foreground",
				"with active INEC canopy tables and orderly queues visible 15 meters ahead",
				"with dusty sunglasses, tally notebooks, and water bottles held by field agents",
			},
			"south": {
				"with a supervisor's lanyard tag, tally pad, and folded umbrella in the lower foreground",
				"with calm polling queues and green INEC banners visible across the school courtyard",
				"with parked motorcycles, plastic chairs, and field notebooks held by agents",
			},
		},
		lighting: map[string][]string{
			"north": {
				"bright clear midday Sahelian sunlight with sharp natural ground shadows",
				"warm dusty afternoon sun with realistic mobile exposure contrast",
				"harsh overhead noon sun softened slightly under broad tree shade",
			},
			"south": {
				"bright humid tropical midday light with soft clouds overhead",
				"warm sunny afternoon light filtering through tall oil palms",
				"bright coastal daylight with natural lens glare off concrete walkways",
			},
		},
	},
	{
		folder:     "11-supervisor-logistics",
		role:       "supervisor",
		weightType: "supervisor",
		times:      []string{"at 7:35 AM", "at 8:05 AM", "at 11:45 AM"},
		cameras:    commonCameras,
		actions: map[string][]string{
			"north": {
				"showing NYSC corps members in green vests loading blue plastic ballot boxes and black BVAS cases into waiting minibuses and pickups",
				"as an INEC logistics officer checks off ward dispatch sheets on a clipboard beside stacked cardboard voting cubicles",
				"showing a row of white commercial buses lined up at the RAC awaiting late departure while supervisors watch closely",
				"as a RAC technician examines three handheld BVAS tablets plugged into portable power banks on a wooden bench",
				"showing thick stacks of sealed nylon material sacks laid out across a concrete veranda for morning distribution",
				"as party supervisors in kaftans inspect dispatch manifests alongside drivers preparing to depart for polling units",
			},
			"south": {
				"showing INEC ad-hoc staff in green vests loading sealed black ballot box trunks and cartons into waiting commuter buses and pickups",
				"as staff wrap cardboard voting screens and paper sacks in clear waterproof tarps before loading RAC vehicles",
				"showing a technical support desk where an INEC technician tests multiple BVAS tablets connected to power banks",
				"as party supervisors wearing lanyard tags monitor morning dispatch checklists beside stacked ballot boxes",
				"showing delayed material staging with drivers and NYSC corps members organizing unit sacks across the asphalt bay",
				"as presiding officers sign dispatch forms on clipboards before carrying green INEC bags to waiting vans",
			},
		},
		props: map[string][]string{
			"north": {
				"with stacked blue ballot boxes, cardboard voting booths, and black BVAS protective cases",
				"with dispatch clipboards, marker pens, and open minibus rear doors",
				"with multiple BVAS devices, USB cables, and portable power banks on a wooden bench",
			},
			"south": {
				"with clear waterproof plastic tarps, green INEC canvas bags, and stacked cardboard screens",
				"with open van tailgates, clipboards, and sealed black plastic storage trunks",
				"with testing BVAS tablets, spare power banks, and supervisor lanyards",
			},
		},
		lighting: map[string][]string{
			"north": {
				"crisp bright early-morning Sahelian sun casting clean shadows across the loading yard",
				"warm dusty morning light with sharp glare on white vehicle paint",
				"bright shaded veranda light contrasting with sunlit gravel outside",
			},
			"south": {
				"humid overcast morning daylight with damp sheen on asphalt loading areas",
				"warm tropical morning sun breaking over zinc roofs and loading vans",
				"bright humid mid-morning light with slight motion blur on busy staff",
			},
		},
	},
	{
		folder:     "12-supervisor-security",
		role:       "supervisor",
		weightType: "supervisor",
		times:      []string{"at 4:30 PM", "at 9:15 PM", "at 10:45 PM"},
		cameras:    shakyCameras,
		actions: map[string][]string{
			"north": {
				"outside a fenced collation centre gate showing parked police patrol pickup trucks with flashing blue-red roof lights and metal barriers",
				"showing uniformed security officers standing shoulder-to-shoulder at a concrete archway holding back a noisy crowd gesturing outside",
				"inside a collation hall lobby as two unarmed NSCDC officers step calmly between arguing party supervisors to restore order",
				"showing accredited supervisors holding up laminated lanyard badges at a guarded metal gate to gain entry",
				"outside a council collation gate where security personnel check vehicle credentials beside flashing patrol headlights",
				"showing a tense late-afternoon verbal standoff outside a ward center entrance under heavy security presence",
			},
			"south": {
				"outside a council collation secretariat showing security patrol vans flashing amber and blue lights across damp evening pavement",
				"showing uniformed police officers standing guard behind locked iron gates while agitated crowd members gesture from across the road",
				"inside a bright collation hall as party supervisors stand beside a table gesturing in a heated tally dispute while security officers step in",
				"showing security personnel checking accreditation tags at a fenced collation entrance amidst evening tension",
				"outside a town hall collation centre where patrol vehicles block the access lane as anxious supervisors wait along the wall",
				"showing tense crowd-control barricades at a local government collation gate under streetlights and patrol headlights",
			},
		},
		props: map[string][]string{
			"north": {
				"with steel crowd barriers, flashing patrol roof lights, and laminated supervisor tags",
				"with locked metal perimeter gates, security vests, and dusty road edges",
				"with raised clipboards and folders inside a bright fluorescent collation lobby",
			},
			"south": {
				"with damp evening pavement reflecting flashing patrol beacons and iron railings",
				"with locked iron compound gates, uniformed vests, and accreditation lanyards",
				"with waved paper folders and plastic chairs inside a tense collation corridor",
			},
		},
		lighting: map[string][]string{
			"north": {
				"dark night street scene lit by harsh patrol headlights, flashing roof lights, and high-ISO phone grain",
				"harsh dusty late-afternoon sun with shaky framing and tense shadows",
				"bright overhead fluorescent lobby light with rapid handheld motion blur",
			},
			"south": {
				"humid dark night scene illuminated by streetlights and vivid blue-red patrol light reflections on wet asphalt",
				"low-light evening smartphone grain with lens flare from parked patrol headlights",
				"harsh indoor fluorescent hall glare with slight chaotic camera tilt",
			},
		},
	},
}

// main creates the scenario folders and writes unique image prompts to prompt.txt in each one.
func main() {
	var (
		outDir         string
		seed           int64
		activeCount    int
		agentCount     int
		supCount       int
		createVideoDir bool
	)

	// Read command-line options (output folder, random seed, and how many prompts to make)
	flag.StringVar(&outDir, "out", "election-demo", "Output root directory (e.g. election-demo)")
	flag.Int64Var(&seed, "seed", 20270225, "Deterministic PRNG seed")
	flag.IntVar(&activeCount, "active", 600, "Unique image prompts per region for 3-active")
	flag.IntVar(&agentCount, "agent", 180, "Unique image prompts per region for all other agent scenarios")
	flag.IntVar(&supCount, "supervisor", 100, "Unique image prompts per region for supervisor scenarios (9-12)")
	flag.BoolVar(&createVideoDir, "create-video-dirs", true, "Create empty north-videos and south-videos directories")
	flag.Parse()

	// If run from apps/api, save into the repo root's election-demo folder
	resolvedOut := outDir
	if outDir == "election-demo" {
		if _, err := os.Stat("apps/api"); os.IsNotExist(err) {
			resolvedOut = filepath.Join("..", "..", "election-demo")
		}
	}

	rng := rand.New(rand.NewSource(seed))
	started := time.Now()
	totalPrompts := 0
	totalFiles := 0

	// Loop through every scenario and region to build folders and write prompt.txt
	for _, sc := range scenarios {
		targetCount := agentCount
		switch sc.weightType {
		case "active":
			targetCount = activeCount
		case "supervisor":
			targetCount = supCount
		}

		for _, reg := range regions {
			// Create the image folder (e.g. election-demo/1-just-arrived/north-images)
			imgDir := filepath.Join(resolvedOut, sc.folder, reg.slug+"-images")
			if err := os.MkdirAll(imgDir, 0755); err != nil {
				log.Fatalf("mkdir %s: %v", imgDir, err)
			}

			// Also create an empty video folder if enabled
			if createVideoDir {
				vidDir := filepath.Join(resolvedOut, sc.folder, reg.slug+"-videos")
				if err := os.MkdirAll(vidDir, 0755); err != nil {
					log.Fatalf("mkdir %s: %v", vidDir, err)
				}
			}

			// Generate unique prompts and write them to prompt.txt
			prompts := generateUniquePrompts(rng, sc, reg, targetCount)
			outPath := filepath.Join(imgDir, "prompt.txt")
			content := strings.Join(prompts, "\n") + "\n"
			if err := os.WriteFile(outPath, []byte(content), 0644); err != nil {
				log.Fatalf("write %s: %v", outPath, err)
			}

			totalPrompts += len(prompts)
			totalFiles++
			fmt.Printf("%-38s %-14s %4d prompts\n", sc.folder, reg.slug+"-images", len(prompts))
		}
	}

	fmt.Printf("\nGenerated %d unique prompts across %d files in %s (%s)\n",
		totalPrompts, totalFiles, resolvedOut, time.Since(started).Round(time.Millisecond))
}

// generateUniquePrompts mixes camera, time, place, action, crowd, prop, and lighting
// into `target` unique image prompts for one scenario and region.
func generateUniquePrompts(rng *rand.Rand, sc scenarioSpec, reg regionDNA, target int) []string {
	// Pick the right kind of place (indoor hall, RAC dispatch site, or polling unit)
	var venues []string
	switch sc.folder {
	case "9-supervisor-collation-centre":
		venues = reg.indoorHall
	case "11-supervisor-logistics":
		venues = reg.racSites
	default:
		venues = reg.settings
	}

	actions := sc.actions[reg.slug]
	props := sc.props[reg.slug]
	lighting := sc.lighting[reg.slug]
	crowds := reg.crowds

	seen := make(map[string]struct{}, target)
	out := make([]string, 0, target)

	// Keep picking random combos until we have `target` unique prompts
	maxAttempts := target * 25
	for attempt := 0; attempt < maxAttempts && len(out) < target; attempt++ {
		cam := sc.cameras[rng.Intn(len(sc.cameras))]
		t := sc.times[rng.Intn(len(sc.times))]
		venue := venues[rng.Intn(len(venues))]
		act := actions[rng.Intn(len(actions))]
		crowd := crowds[rng.Intn(len(crowds))]
		prop := props[rng.Intn(len(props))]
		light := lighting[rng.Intn(len(lighting))]

		// Build clean natural language tailored for Google Gemini / Nano Banana (zero Midjourney flags)
		var prompt string
		if sc.folder == "9-supervisor-collation-centre" || sc.folder == "11-supervisor-logistics" || sc.folder == "12-supervisor-security" {
			prompt = fmt.Sprintf(
				"%s %s %s, %s, featuring %s, %s. %s, authentic unedited mobile documentary photography.",
				cam, t, venue, act, crowd, prop, capitalizeFirst(light),
			)
		} else {
			prompt = fmt.Sprintf(
				"%s %s %s, %s, with %s visible in the scene, %s. %s, authentic unedited mobile phone photography.",
				cam, t, venue, act, crowd, prop, capitalizeFirst(light),
			)
		}

		// Skip duplicates
		if _, exists := seen[prompt]; exists {
			continue
		}
		seen[prompt] = struct{}{}
		out = append(out, prompt)
	}

	if len(out) < target {
		log.Fatalf("insufficient unique combinations for %s/%s: wanted %d, got %d", sc.folder, reg.slug, target, len(out))
	}

	return out
}

// capitalizeFirst makes the first letter of a string uppercase.
func capitalizeFirst(s string) string {
	if s == "" {
		return ""
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
